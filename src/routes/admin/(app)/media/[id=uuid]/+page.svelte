<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { adminForm } from "#lib/admin-form.ts";
  import { auditEntityLabel } from "#lib/audit.ts";
  import DeleteCard from "#lib/components/DeleteCard.svelte";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { formatDateTime, formatFileSize } from "#lib/format.ts";
  import { imageUrl, mediaFileUrl } from "#lib/media.ts";
  import { recordHref } from "#lib/record-links.ts";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  // Keep the saved values on the form: by default Superforms resets it after a save.
  const form = adminForm(
    untrack(() => data.form),
    { resetForm: false, taintedMessage: true }
  );
  const { form: formData, errors, enhance, submitting, tainted, isTainted } = form;

  const dirty = $derived(isTainted($tainted));
  const image = $derived(data.image);
  const name = $derived(image.alt || image.originalName || "Image");

  const blocked = $derived(
    !data.canDelete
      ? "Only admins can delete images."
      : data.uses.length > 0
        ? "The website still shows it. Remove it from the pages under “Used on” first."
        : undefined
  );
</script>

<svelte:head>
  <title>{name} | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={resolve("admin/media")} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    Media
  </Button>
  <h1 class="text-2xl font-semibold break-words">{name}</h1>
  <p class="text-sm text-muted-foreground">
    Uploaded {formatDateTime(image.createdAt)}{image.uploadedBy ? ` by ${image.uploadedBy}` : ""}.
  </p>
</div>

<div class="grid max-w-6xl items-start gap-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
  <Card.Root>
    <Card.Content class="gap-6">
      <img
        src={imageUrl(image.key, { width: 1280 })}
        alt={image.alt ?? ""}
        width={image.width}
        height={image.height}
        class="max-h-[32rem] w-full rounded-md bg-muted object-contain"
      />
      <form method="POST" action="?/save" use:enhance>
        <Field.Group>
          <FormErrors errors={$errors._errors} />
          <FormField
            {form}
            name="alt"
            label="Alt text"
            description="What the image shows. Images already placed inside page text keep the alt text they were inserted with."
          >
            {#snippet control(props)}
              <Input {...props} autocomplete="off" bind:value={$formData.alt} />
            {/snippet}
          </FormField>
          <div class="flex items-center gap-2">
            <Button type="submit" disabled={$submitting}>
              {#if $submitting}<Spinner data-icon="inline-start" />{/if}
              Save changes
            </Button>
            {#if dirty}
              <span class="text-sm text-muted-foreground">You have unsaved changes.</span>
            {/if}
          </div>
        </Field.Group>
      </form>
    </Card.Content>
  </Card.Root>

  <div class="flex flex-col gap-4 lg:sticky lg:top-4">
    <Card.Root>
      <Card.Header>
        <Card.Title>Used on</Card.Title>
        <Card.Description>
          {data.uses.length > 0 ? "Pages that show this image." : "No page shows it yet."}
        </Card.Description>
      </Card.Header>
      {#if data.uses.length > 0}
        <Card.Content>
          <ul class="flex flex-col gap-2 text-sm">
            {#each data.uses as use (`${use.type}-${use.id}-${use.place}`)}
              {@const href = recordHref(use.type, use.id)}
              <li class="flex flex-col">
                {#if href}
                  <a {href} class="font-medium underline-offset-4 hover:underline">{use.name}</a>
                {:else}
                  <span class="font-medium">{use.name}</span>
                {/if}
                <span class="text-muted-foreground">
                  {auditEntityLabel(use.type)} · {use.place}
                </span>
              </li>
            {/each}
          </ul>
        </Card.Content>
      {/if}
    </Card.Root>

    <Card.Root>
      <Card.Header>
        <Card.Title>File</Card.Title>
        <Card.Description class="break-all">{image.originalName ?? image.key}</Card.Description>
      </Card.Header>
      <Card.Content>
        <dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
          <dt class="text-muted-foreground">Size</dt>
          <dd>{image.width} × {image.height} pixels, {formatFileSize(image.sizeBytes)}</dd>
          <dt class="text-muted-foreground">Type</dt>
          <dd>{image.mimeType}</dd>
        </dl>
        <Button variant="outline" href={mediaFileUrl(image.key)} target="_blank" rel="noopener">
          Open the original
        </Button>
      </Card.Content>
    </Card.Root>

    <DeleteCard {name} {blocked} />
  </div>
</div>
