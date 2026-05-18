import { TeamRuntimeDetailPage } from "@multica/views/agents";

export default async function TeamDetailRoute({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <TeamRuntimeDetailPage groupId={id} />;
}
