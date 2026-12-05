<script lang="ts">
  import Layout from "./Layout.svelte";

  let {
    name,
    caseNumber,
    treatment
  }: { name: string; caseNumber: string; treatment: string | null } = $props();
</script>

<Layout preheader="Your case manager will contact you within 24 hours.">
  <p>Dear {name},</p>
  <p>
    Thank you for contacting Bondhu Care{treatment ? ` about ${treatment}` : ""}. Your case number
    is <strong>{caseNumber}</strong>.
  </p>
  <p>
    A case manager will contact you within 24 hours. To get opinions from hospitals faster, reply to
    this email with your recent medical reports.
  </p>
  <p>Warm regards,<br />The Bondhu Care team</p>
</Layout>
