<script lang="ts">
  import { encode } from "uqr";

  let { value, label }: { value: string; label: string } = $props();

  // A 4-module quiet zone, as the QR code standard asks for.
  const qr = $derived(encode(value, { border: 4 }));

  /** Every dark module as one path: smaller and faster to draw than a <rect> each. */
  const path = $derived(
    qr.data.flatMap((row, y) => row.map((dark, x) => (dark ? `M${x} ${y}h1v1h-1z` : ""))).join("")
  );
</script>

<svg
  viewBox="0 0 {qr.size} {qr.size}"
  role="img"
  aria-label={label}
  shape-rendering="crispEdges"
  class="size-48 rounded-md bg-white"
>
  <path d={path} fill="#000" />
</svg>
