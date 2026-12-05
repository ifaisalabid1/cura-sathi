<script lang="ts">
  import Layout from "./Layout.svelte";

  let {
    caseNumber,
    name,
    country,
    treatment,
    message,
    adminUrl
  }: {
    caseNumber: string;
    name: string;
    country: string;
    treatment: string | null;
    message: string | null;
    adminUrl: string;
  } = $props();
</script>

<Layout preheader="{caseNumber} from {name}, {country}">
  <p><strong>New enquiry {caseNumber}</strong></p>
  <p>
    {name} · {country}<br />
    Treatment: {treatment ?? "Not specified"}
  </p>
  {#if message}
    <p style="white-space:pre-line;background:#f4f6f8;padding:12px;border-radius:6px;">{message}</p>
  {/if}
  <p>
    <a href={adminUrl} style="color:#0f766e;font-weight:bold;">Open the case in the admin</a>
  </p>
  <p style="font-size:12px;color:#7b8794;">
    Contact details are in the admin only, to keep patient data out of email.
  </p>
</Layout>
