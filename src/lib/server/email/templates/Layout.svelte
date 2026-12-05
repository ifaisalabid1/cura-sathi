<script lang="ts">
  import type { Snippet } from "svelte";

  let { preheader, children }: { preheader: string; children: Snippet } = $props();
</script>

<!-- Email clients ignore <style> unevenly, so every style is inline. -->
<div style="display:none;max-height:0;overflow:hidden;">{preheader}</div>
<table
  role="presentation"
  width="100%"
  cellpadding="0"
  cellspacing="0"
  style="background:#f4f6f8;padding:24px 0;"
>
  <tbody>
    <tr>
      <td align="center">
        <table
          role="presentation"
          width="600"
          cellpadding="0"
          cellspacing="0"
          style="max-width:600px;width:100%;background:#ffffff;border-radius:8px;font-family:Arial,Helvetica,sans-serif;color:#1f2933;"
        >
          <tbody>
            <tr>
              <td style="padding:24px 32px;border-bottom:1px solid #e4e7eb;">
                <strong style="font-size:20px;color:#0f766e;">Bondhu Care</strong>
              </td>
            </tr>
            <tr>
              <td style="padding:32px;font-size:15px;line-height:1.6;">
                {@render children()}
              </td>
            </tr>
            <tr>
              <td
                style="padding:16px 32px;border-top:1px solid #e4e7eb;font-size:12px;color:#7b8794;"
              >
                Bondhu Care · Medical travel assistance in India
              </td>
            </tr>
          </tbody>
        </table>
      </td>
    </tr>
  </tbody>
</table>
