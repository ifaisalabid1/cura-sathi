<script lang="ts">
  import Layout from "./Layout.svelte";

  let { name, url }: { name: string; url: string } = $props();
</script>

<Layout preheader="Choose your password within 1 hour to start using Bondhu Care.">
  <p>Hello {name},</p>
  <p>
    An admin has given you a staff account on Bondhu Care. To start, choose your password within 1
    hour:
  </p>
  <p>
    <a href={url} style="color:#0f766e;font-weight:bold;">Choose your password</a>
  </p>
  <p>
    Then sign in and set up two-factor sign-in with an authenticator app, such as Google
    Authenticator. Keep your phone nearby.
  </p>
  <p>
    If the link has expired, open the sign-in page, choose "Forgot your password?" and enter this
    email address. We'll send you a new link.
  </p>
</Layout>
