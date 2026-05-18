import { useParams } from "react-router-dom";
import { TeamRuntimeDetailPage as SharedTeamRuntimeDetailPage } from "@multica/views/agents";
import { useDocumentTitle } from "@/hooks/use-document-title";

export function TeamDetailPage() {
  const { id } = useParams<{ id: string }>();
  useDocumentTitle("Group");
  if (!id) return null;
  return <SharedTeamRuntimeDetailPage groupId={id} />;
}
