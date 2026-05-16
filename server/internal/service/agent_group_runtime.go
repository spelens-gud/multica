package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/multica-ai/multica/server/internal/util"
	db "github.com/multica-ai/multica/server/pkg/db/generated"
)

// CancelTasksForAgentGroupThread stops active coordinator tasks attached to a
// group thread. Group-runtime tasks are context-backed, so cancellation is
// keyed by the serialized thread id in agent_task_queue.context.
func (s *TaskService) CancelTasksForAgentGroupThread(ctx context.Context, threadID pgtype.UUID) ([]db.AgentTaskQueue, error) {
	cancelled, err := s.Queries.CancelAgentTasksByGroupThread(ctx, util.UUIDToString(threadID))
	if err != nil {
		return nil, err
	}
	s.BroadcastCancelledTasks(ctx, cancelled)
	return cancelled, nil
}

// PropagateAgentGroupThreadResult settles delegations waiting on this target
// thread and appends a result message back to each source thread.
func (s *TaskService) PropagateAgentGroupThreadResult(ctx context.Context, thread db.AgentGroupThread, status string, result []byte) error {
	delegations, err := s.Queries.ListAgentDelegations(ctx, db.ListAgentDelegationsParams{
		WorkspaceID:    thread.WorkspaceID,
		TargetThreadID: thread.ID,
		Limit:          100,
	})
	if err != nil {
		return err
	}
	for _, delegation := range delegations {
		if _, err := s.Queries.UpdateAgentDelegation(ctx, db.UpdateAgentDelegationParams{
			ID:          delegation.ID,
			WorkspaceID: delegation.WorkspaceID,
			Status:      pgtype.Text{String: status, Valid: true},
			Result:      result,
		}); err != nil {
			return err
		}
		if err := s.createDelegationResultMessage(ctx, delegation, status, result); err != nil {
			slog.Warn("agent group runtime: failed to append delegation result message",
				"delegation_id", util.UUIDToString(delegation.ID),
				"error", err,
			)
		}
	}
	return nil
}

// AppendAgentDelegationResult records a single delegation result on the source
// thread without looking up by target thread. Used by cancellation paths where
// the target thread may already have been cancelled or may not exist.
func (s *TaskService) AppendAgentDelegationResult(ctx context.Context, delegation db.AgentDelegation, status string, result []byte) error {
	return s.createDelegationResultMessage(ctx, delegation, status, result)
}

// SweepTimedOutAgentDelegations fails delegations that exceeded their
// per-delegation timeout and mirrors that failure to target/source threads.
func (s *TaskService) SweepTimedOutAgentDelegations(ctx context.Context) int {
	expired, err := s.Queries.ExpireTimedOutAgentDelegations(ctx)
	if err != nil {
		slog.Warn("agent group runtime: failed to expire timed-out delegations", "error", err)
		return 0
	}
	for _, delegation := range expired {
		result := delegation.Result
		if len(result) == 0 {
			result = []byte(`{"reason":"timeout"}`)
		}
		if delegation.TargetThreadID.Valid {
			thread, err := s.Queries.UpdateAgentGroupThread(ctx, db.UpdateAgentGroupThreadParams{
				ID:          delegation.TargetThreadID,
				WorkspaceID: delegation.WorkspaceID,
				Status:      pgtype.Text{String: "failed", Valid: true},
				Result:      result,
			})
			if err != nil {
				slog.Warn("agent group runtime: failed to fail timed-out target thread",
					"delegation_id", util.UUIDToString(delegation.ID),
					"thread_id", util.UUIDToString(delegation.TargetThreadID),
					"error", err,
				)
			} else {
				if _, cancelErr := s.CancelTasksForAgentGroupThread(ctx, thread.ID); cancelErr != nil {
					slog.Warn("agent group runtime: failed to cancel timed-out thread tasks",
						"thread_id", util.UUIDToString(thread.ID),
						"error", cancelErr,
					)
				}
			}
		}
		if err := s.createDelegationResultMessage(ctx, delegation, "failed", result); err != nil {
			slog.Warn("agent group runtime: failed to append timeout result message",
				"delegation_id", util.UUIDToString(delegation.ID),
				"error", err,
			)
		}
	}
	return len(expired)
}

func (s *TaskService) createDelegationResultMessage(ctx context.Context, delegation db.AgentDelegation, status string, result []byte) error {
	if !delegation.SourceThreadID.Valid {
		return nil
	}
	content := fmt.Sprintf("Delegation %s: %s", status, string(result))
	params := db.CreateAgentGroupMessageParams{
		WorkspaceID: delegation.WorkspaceID,
		ThreadID:    delegation.SourceThreadID,
		SourceType:  "group",
		MessageType: "result",
		Content:     content,
		Payload:     result,
		Provenance:  []byte(`{"source":"agent_group_delegation"}`),
	}
	if delegation.TargetGroupID.Valid {
		params.SourceGroupID = delegation.TargetGroupID
	}
	_, err := s.Queries.CreateAgentGroupMessage(ctx, params)
	return err
}
