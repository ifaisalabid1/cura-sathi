<script lang="ts">
  import Layout from "./Layout.svelte";

  let { name, url }: { name: string; url: string } = $props();
</script>

<Layout preheader="Use this link within 1 hour to choose a new password.">
  <p>Hello {name},</p>
  <p>
    We received a request to reset the password for your Bondhu Care staff account. To choose a new
    password, open this link within 1 hour:
  </p>
  <p>
    <a href={url} style="color:#0f766e;font-weight:bold;">Choose a new password</a>
  </p>
  <p>
    If you didn't ask for this, you can ignore this email: your password stays the same. If it keeps
    happening, tell an admin.
  </p>
</Layout>
