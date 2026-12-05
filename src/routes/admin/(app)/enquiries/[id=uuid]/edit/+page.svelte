<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { toast } from "svelte-sonner";
  import { adminForm } from "#lib/admin-form.ts";
  import FormErrors from "#lib/components/FormErrors.svelte";
  import FormField from "#lib/components/FormField.svelte";
  import NullableSelect from "#lib/components/NullableSelect.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import { Checkbox } from "#lib/components/ui/checkbox/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { caseNumber } from "#lib/enquiry-workflow.ts";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const form = adminForm(
    untrack(() => data.form),
    {
      onResult({ result }) {
        if (result.type === "redirect") toast.success("Details saved.");
      }
    }
  );
  const { form: formData, errors, enhance, submitting } = form;

  const casePage = $derived(resolve("/admin/(app)/enquiries/[id=uuid]", { id: data.id }));
</script>

<svelte:head>
  <title>Edit {caseNumber(data.number)} | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={casePage} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    {caseNumber(data.number)}
  </Button>
  <h1 class="text-2xl font-semibold">Edit the patient's details</h1>
  <p class="text-sm text-muted-foreground">
    Their original message stays as they sent it: add anything new as a note on the case.
  </p>
</div>

<Card.Root class="max-w-2xl">
  <Card.Content>
    <form method="POST" use:enhance>
      <Field.Group>
        <FormErrors errors={$errors._errors} />
        <FormField {form} name="fullName" label="Full name">
          {#snippet control(props)}
            <Input {...props} autocomplete="off" bind:value={$formData.fullName} />
          {/snippet}
        </FormField>
        <FormField {form} name="countryCode" label="Country they live in">
          {#snippet control(props)}
            <NullableSelect
              {...props}
              bind:value={
                () => $formData.countryCode || null, (code) => ($formData.countryCode = code ?? "")
              }
              options={data.options.countries}
              emptyLabel="Choose a country"
            />
          {/snippet}
        </FormField>
        <FormField
          {form}
          name="phone"
          label="Phone"
          description="With the country code if it isn't from their country, e.g. +880 1712 345678."
        >
          {#snippet control(props)}
            <Input {...props} type="tel" autocomplete="off" bind:value={$formData.phone} />
          {/snippet}
        </FormField>
        <FormField
          {form}
          name="whatsappAvailable"
          label="They use WhatsApp on this number"
          orientation="horizontal"
        >
          {#snippet control(props)}
            <Checkbox {...props} bind:checked={$formData.whatsappAvailable} />
          {/snippet}
        </FormField>
        <FormField {form} name="email" label="Email (optional)">
          {#snippet control(props)}
            <Input
              {...props}
              type="email"
              autocomplete="off"
              bind:value={() => $formData.email ?? "", (email) => ($formData.email = email || null)}
            />
          {/snippet}
        </FormField>
        <FormField {form} name="patientAge" label="Patient's age (optional)">
          {#snippet control(props)}
            <Input
              {...props}
              type="number"
              min={0}
              max={120}
              class="max-w-24"
              bind:value={$formData.patientAge}
            />
          {/snippet}
        </FormField>
        <FormField {form} name="treatmentId" label="Treatment">
          {#snippet control(props)}
            <NullableSelect
              {...props}
              bind:value={$formData.treatmentId}
              options={data.options.treatments}
              emptyLabel="Not decided yet"
            />
          {/snippet}
        </FormField>
        <FormField {form} name="hospitalId" label="Hospital">
          {#snippet control(props)}
            <NullableSelect
              {...props}
              bind:value={$formData.hospitalId}
              options={data.options.hospitals}
              emptyLabel="Not decided yet"
            />
          {/snippet}
        </FormField>
        <FormField {form} name="doctorId" label="Doctor">
          {#snippet control(props)}
            <NullableSelect
              {...props}
              bind:value={$formData.doctorId}
              options={data.options.doctors}
              emptyLabel="Not decided yet"
            />
          {/snippet}
        </FormField>
        <div class="flex gap-2">
          <Button type="submit" disabled={$submitting}>
            {#if $submitting}<Spinner data-icon="inline-start" />{/if}
            Save details
          </Button>
          <Button variant="ghost" href={casePage}>Cancel</Button>
        </div>
      </Field.Group>
    </form>
  </Card.Content>
</Card.Root>
