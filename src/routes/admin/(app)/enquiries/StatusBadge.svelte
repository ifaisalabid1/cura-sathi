<script lang="ts">
  import { Badge, type BadgeVariant } from "#lib/components/ui/badge/index.ts";
  import { STATUS_LABELS, type EnquiryStatus } from "#lib/enquiry-workflow.ts";

  let { status }: { status: EnquiryStatus } = $props();

  /** New cases stand out; closed ones recede. */
  const VARIANTS: Partial<Record<EnquiryStatus, BadgeVariant>> = {
    new: "default",
    lost: "outline",
    spam: "destructive"
  };
</script>

<Badge variant={VARIANTS[status] ?? "secondary"}>{STATUS_LABELS[status]}</Badge>
