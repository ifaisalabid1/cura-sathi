<script lang="ts">
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import PencilIcon from "@lucide/svelte/icons/pencil";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import { caseNumber, NEXT_STATUSES, SOURCE_LABELS } from "#lib/enquiry-workflow.ts";
  import { countryName, formatDateTime, formatFileSize } from "#lib/format.ts";
  import { can } from "#lib/permissions.ts";
  import StatusBadge from "../StatusBadge.svelte";
  import AssignForm from "./AssignForm.svelte";
  import DeleteEnquiry from "./DeleteEnquiry.svelte";
  import { describe, type HistoryContext } from "./history.ts";
  import NoteForm from "./NoteForm.svelte";
  import StatusForm from "./StatusForm.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  // The server checks again; these only decide which controls to show.
  const canUpdate = $derived(can(data.user.role, { enquiry: ["update"] }));
  const canAssign = $derived(can(data.user.role, { enquiry: ["assign"] }));
  const canDelete = $derived(can(data.user.role, { enquiry: ["delete"] }));

  const enquiry = $derived(data.enquiry);
  const about = $derived(
    [enquiry.treatment?.name, enquiry.hospital?.name, enquiry.doctor?.name].filter(Boolean)
  );
  const historyContext: HistoryContext = $derived({
    staff: new Map(data.handlers.map((handler) => [handler.id, handler.name])),
    reports: new Map(
      enquiry.attachments.map(({ media }) => [media.id, media.originalName ?? "a report"])
    )
  });
  /** Website enquiries have no "created" entry: their history starts when they arrived. */
  const receivedFromWebsite = $derived(
    !data.history.some((entry) => entry.action === "enquiry.create")
  );
  const attribution = $derived(
    [
      ["Landing page", enquiry.attribution?.landingPage],
      ["Referrer", enquiry.attribution?.referrer],
      ["Campaign source", enquiry.attribution?.utmSource],
      ["Campaign medium", enquiry.attribution?.utmMedium],
      ["Campaign", enquiry.attribution?.utmCampaign]
    ].filter((entry): entry is [string, string] => Boolean(entry[1]))
  );
</script>

<svelte:head>
  <title>{caseNumber(enquiry.number)} | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={resolve("admin/enquiries")} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    Enquiries
  </Button>
  <div class="flex flex-wrap items-center gap-3">
    <h1 class="text-2xl font-semibold">{caseNumber(enquiry.number)}: {enquiry.fullName}</h1>
    <StatusBadge status={enquiry.status} />
  </div>
  <p class="text-sm text-muted-foreground">
    Received {formatDateTime(enquiry.createdAt)} · {SOURCE_LABELS[enquiry.source]}
  </p>
</div>

<div class="grid gap-6 lg:grid-cols-3">
  <div class="flex flex-col gap-6 lg:col-span-2">
    <Card.Root>
      <Card.Header>
        <Card.Title>Enquiry</Card.Title>
        <Card.Description>
          {about.length > 0 ? about.join(" · ") : "General enquiry"}
        </Card.Description>
      </Card.Header>
      <Card.Content>
        {#if enquiry.message}
          <p class="text-sm whitespace-pre-line">{enquiry.message}</p>
        {:else}
          <p class="text-sm text-muted-foreground">No message.</p>
        {/if}
      </Card.Content>
    </Card.Root>

    <Card.Root>
      <Card.Header>
        <Card.Title>Notes</Card.Title>
        <Card.Description>Internal: the patient never sees these.</Card.Description>
      </Card.Header>
      <Card.Content class="flex flex-col gap-6">
        {#if canUpdate}
          <NoteForm data={data.noteForm} />
        {/if}
        {#if enquiry.notes.length === 0}
          <p class="text-sm text-muted-foreground">No notes yet.</p>
        {:else}
          <ol class="flex flex-col gap-4">
            {#each enquiry.notes as note (note.id)}
              <li class="flex flex-col gap-1 text-sm">
                <p class="text-muted-foreground">
                  {note.author?.name ?? "Former staff member"} · {formatDateTime(note.createdAt)}
                </p>
                <p class="whitespace-pre-line">{note.body}</p>
              </li>
            {/each}
          </ol>
        {/if}
      </Card.Content>
    </Card.Root>
    <Card.Root>
      <Card.Header>
        <Card.Title>History</Card.Title>
      </Card.Header>
      <Card.Content>
        <ol class="flex flex-col gap-3 text-sm">
          {#each data.history as entry, index (index)}
            <li class="flex flex-col">
              <span>{describe(entry, historyContext)}</span>
              <span class="text-muted-foreground">{formatDateTime(entry.createdAt)}</span>
            </li>
          {/each}
          {#if receivedFromWebsite}
            <li class="flex flex-col">
              <span>Received from the website</span>
              <span class="text-muted-foreground">{formatDateTime(enquiry.createdAt)}</span>
            </li>
          {/if}
        </ol>
      </Card.Content>
    </Card.Root>
  </div>

  <div class="flex flex-col gap-6">
    <Card.Root>
      <Card.Header>
        <Card.Title>Patient</Card.Title>
        {#if canUpdate}
          <Card.Action>
            <Button
              variant="outline"
              size="sm"
              href={resolve("/admin/(app)/enquiries/[id=uuid]/edit", { id: enquiry.id })}
            >
              <PencilIcon data-icon="inline-start" />
              Edit
            </Button>
          </Card.Action>
        {/if}
      </Card.Header>
      <Card.Content>
        <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
          <dt class="text-muted-foreground">Name</dt>
          <dd>{enquiry.fullName}</dd>
          <dt class="text-muted-foreground">Phone</dt>
          <dd class="flex flex-col">
            <a href="tel:{enquiry.phone}" class="underline-offset-4 hover:underline">
              {enquiry.phone}
            </a>
            {#if enquiry.whatsappAvailable}
              <a
                href="https://wa.me/{enquiry.phone.slice(1)}"
                target="_blank"
                rel="noopener noreferrer"
                class="text-muted-foreground underline-offset-4 hover:underline"
              >
                Message on WhatsApp
              </a>
            {/if}
          </dd>
          <dt class="text-muted-foreground">Email</dt>
          <dd class="break-all">
            {#if enquiry.email}
              <a href="mailto:{enquiry.email}" class="underline-offset-4 hover:underline">
                {enquiry.email}
              </a>
            {:else}
              <span class="text-muted-foreground">Not given</span>
            {/if}
          </dd>
          <dt class="text-muted-foreground">Country</dt>
          <dd>{countryName(enquiry.countryCode)}</dd>
          <dt class="text-muted-foreground">Age</dt>
          <dd>{enquiry.patientAge ?? "Not given"}</dd>
        </dl>
      </Card.Content>
    </Card.Root>

    <Card.Root>
      <Card.Header>
        <Card.Title>Case</Card.Title>
      </Card.Header>
      <Card.Content class="flex flex-col gap-6">
        <!-- New forms for each change: their starting values come from the case as it is now. -->
        {#key enquiry.updatedAt.getTime()}
          {#if canUpdate && NEXT_STATUSES[enquiry.status].length > 0}
            <StatusForm data={data.statusForm} current={enquiry.status} />
          {/if}
          {#if canAssign || (canUpdate && !enquiry.assignedTo)}
            <AssignForm
              data={data.assignForm}
              handlers={data.handlers}
              {canAssign}
              userId={data.user.id}
            />
          {/if}
        {/key}
        <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
          {#if !canAssign}
            <dt class="text-muted-foreground">Assigned to</dt>
            <dd>{enquiry.assignedTo?.name ?? "Unassigned"}</dd>
          {/if}
          {#if enquiry.status === "lost" && enquiry.lostReason}
            <dt class="text-muted-foreground">Lost because</dt>
            <dd>{enquiry.lostReason}</dd>
          {/if}
          <dt class="text-muted-foreground">Consent</dt>
          <dd>{formatDateTime(enquiry.consentAt)}</dd>
        </dl>
      </Card.Content>
    </Card.Root>

    <Card.Root>
      <Card.Header>
        <Card.Title>Medical reports</Card.Title>
      </Card.Header>
      <Card.Content>
        {#if enquiry.attachments.length === 0}
          <p class="text-sm text-muted-foreground">None uploaded.</p>
        {:else}
          <ul class="flex flex-col gap-2 text-sm">
            {#each enquiry.attachments as { media } (media.id)}
              <li class="flex justify-between gap-2">
                <!-- Not enhanced: the browser follows the redirect to the file and stays here. -->
                <form method="POST" action="?/download" class="min-w-0">
                  <input type="hidden" name="mediaId" value={media.id} />
                  <button
                    type="submit"
                    class="max-w-full truncate text-left underline underline-offset-4 hover:text-muted-foreground"
                  >
                    {media.originalName ?? "Report"}
                  </button>
                </form>
                <span class="shrink-0 text-muted-foreground">
                  {formatFileSize(media.sizeBytes)}
                </span>
              </li>
            {/each}
          </ul>
        {/if}
      </Card.Content>
    </Card.Root>

    {#if attribution.length > 0}
      <Card.Root>
        <Card.Header>
          <Card.Title>How they found us</Card.Title>
        </Card.Header>
        <Card.Content>
          <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
            {#each attribution as [label, value] (label)}
              <dt class="text-muted-foreground">{label}</dt>
              <dd class="break-all">{value}</dd>
            {/each}
          </dl>
        </Card.Content>
      </Card.Root>
    {/if}
    {#if canDelete}
      <Card.Root>
        <Card.Header>
          <Card.Title>Erase this enquiry</Card.Title>
          <Card.Description>
            For when the patient asks for their data to be deleted.
          </Card.Description>
        </Card.Header>
        <Card.Footer>
          <DeleteEnquiry caseNumber={caseNumber(enquiry.number)} />
        </Card.Footer>
      </Card.Root>
    {/if}
  </div>
</div>
