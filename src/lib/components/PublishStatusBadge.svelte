<script lang="ts">
  import { Badge, type BadgeVariant } from "#lib/components/ui/badge/index.ts";
  import { PUBLISH_STATUS_LABELS, type PublishStatus } from "#lib/publishing.ts";

  let { status }: { status: PublishStatus } = $props();

  /** Live pages stand out; archived ones recede. */
  const VARIANTS: Record<PublishStatus, BadgeVariant> = {
    draft: "secondary",
    published: "default",
    archived: "outline"
  };
</script>

<Badge variant={VARIANTS[status]}>{PUBLISH_STATUS_LABELS[status]}</Badge>
