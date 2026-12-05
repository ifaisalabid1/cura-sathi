<script lang="ts">
  import { untrack } from "svelte";
  import { resolve } from "$app/paths";
  import ArrowLeftIcon from "@lucide/svelte/icons/arrow-left";
  import { toast } from "svelte-sonner";
  import { adminForm } from "#lib/admin-form.ts";
  import FormField from "#lib/components/FormField.svelte";
  import NullableSelect from "#lib/components/NullableSelect.svelte";
  import { Button } from "#lib/components/ui/button/index.ts";
  import * as Card from "#lib/components/ui/card/index.ts";
  import { Checkbox } from "#lib/components/ui/checkbox/index.ts";
  import * as Field from "#lib/components/ui/field/index.ts";
  import { Input } from "#lib/components/ui/input/index.ts";
  import * as NativeSelect from "#lib/components/ui/native-select/index.ts";
  import { Spinner } from "#lib/components/ui/spinner/index.ts";
  import { Textarea } from "#lib/components/ui/textarea/index.ts";
  import { SOURCE_LABELS } from "#lib/enquiry-workflow.ts";
  import FormErrors from "../[id=uuid]/FormErrors.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const form = adminForm(
    untrack(() => data.form),
    {
      onResult({ result }) {
        if (result.type === "redirect") toast.success("Enquiry logged and assigned to you.");
      }
    }
  );
  const { form: formData, errors, enhance, submitting } = form;

  /** Leads staff log arrive by these routes; website ones log themselves. */
  const sources = (["whatsapp", "phone", "email", "referral"] as const).map((value) => ({
    value,
    label: SOURCE_LABELS[value]
  }));
</script>

<svelte:head>
  <title>Log an enquiry | Bondhu Care admin</title>
</svelte:head>

<div class="flex flex-col gap-2">
  <Button variant="link" href={resolve("admin/enquiries")} class="self-start px-0">
    <ArrowLeftIcon data-icon="inline-start" />
    Enquiries
  </Button>
  <h1 class="text-2xl font-semibold">Log an enquiry</h1>
  <p class="text-sm text-muted-foreground">
    For a patient who reached us by WhatsApp, phone, email or a referral. It's assigned to you, and
    they get an email with their case number if you add their email address.
  </p>
</div>

<Card.Root class="max-w-2xl">
  <Card.Content>
    <form method="POST" use:enhance>
      <Field.Group>
        <FormErrors errors={$errors._errors} />
        <FormField {form} name="source" label="How they reached us">
          {#snippet control(props)}
            <NativeSelect.Root {...props} bind:value={$formData.source} class="w-full">
              {#each sources as source (source.value)}
                <NativeSelect.Option value={source.value}>{source.label}</NativeSelect.Option>
              {/each}
            </NativeSelect.Root>
          {/snippet}
        </FormField>
        <!-- PATIENT FIELDS: start -->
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
              class="w-24"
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
        <!-- PATIENT FIELDS: end -->
        <FormField {form} name="message" label="What they need (optional)">
          {#snippet control(props)}
            <Textarea
              {...props}
              rows={4}
              maxlength={2000}
              bind:value={
                () => $formData.message ?? "", (text) => ($formData.message = text || null)
              }
            />
          {/snippet}
        </FormField>
        <FormField
          {form}
          name="consent"
          label="They agreed to the privacy notice"
          description="Read them the privacy notice, or send it to them, before you log their details."
          orientation="horizontal"
        >
          {#snippet control(props)}
            <Checkbox {...props} bind:checked={$formData.consent} />
          {/snippet}
        </FormField>
        <Button type="submit" disabled={$submitting} class="self-start">
          {#if $submitting}<Spinner data-icon="inline-start" />{/if}
          Log enquiry
        </Button>
      </Field.Group>
    </form>
  </Card.Content>
</Card.Root>
