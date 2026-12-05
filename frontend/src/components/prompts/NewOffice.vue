<template>
  <div class="card floating">
    <div class="card-title">
      <h2>{{ title }}</h2>
    </div>

    <div class="card-content">
      <p>Name your new {{ noun }}.</p>
      <input
        id="focus-prompt"
        class="input input--block"
        type="text"
        @keyup.enter="submit"
        v-model.trim="name"
      />
      <p class="hint">It's saved as {{ fileName || "..." }}.</p>
    </div>

    <div class="card-action">
      <button
        class="button button--flat button--grey"
        @click="layoutStore.closeHovers"
      >
        {{ t("buttons.cancel") }}
      </button>
      <button class="button button--flat" @click="submit">
        {{ t("buttons.create") }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { useFileStore } from "@/stores/file";
import { useLayoutStore } from "@/stores/layout";
import { office } from "@/api";
import url from "@/utils/url";

const $showError = inject<IToastError>("$showError")!;
const fileStore = useFileStore();
const layoutStore = useLayoutStore();
// The Sidebar passes which kind of document through the prompt.
const kind = ((layoutStore.currentPrompt?.props as { kind?: string } | null)
  ?.kind ?? "docx") as "docx" | "xlsx" | "pptx";
const route = useRoute();
const router = useRouter();
const { t } = useI18n();

const names = {
  docx: ["Word document", "Document"],
  xlsx: ["Excel workbook", "Workbook"],
  pptx: ["PowerPoint presentation", "Presentation"],
} as const;
const title = computed(() => `New ${names[kind][0]}`);
const noun = computed(() => names[kind][0].toLowerCase());
const name = ref<string>(names[kind][1]);
const fileName = computed(() =>
  name.value
    ? name.value.toLowerCase().endsWith(`.${kind}`)
      ? name.value
      : `${name.value}.${kind}`
    : ""
);

const submit = async (event: Event) => {
  event.preventDefault();
  if (!fileName.value) return;

  let uri = fileStore.isFiles ? route.path + "/" : "/";
  if (!fileStore.isListing) {
    uri = url.removeLastDir(uri) + "/";
  }
  uri += encodeURIComponent(fileName.value);
  uri = uri.replace("//", "/");

  try {
    await office.newDocument(uri, kind);
    layoutStore.closeHovers();
    router.push({ path: uri });
  } catch (e) {
    layoutStore.closeHovers();
    if (e instanceof Error) {
      $showError(
        /^409/.test(e.message) || /already/i.test(e.message)
          ? new Error("A file with that name already exists here.")
          : e
      );
    }
  }
};
</script>

<style scoped>
.hint {
  opacity: 0.7;
  font-size: 0.85em;
}
</style>
