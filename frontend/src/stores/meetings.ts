import { defineStore } from "pinia";
import * as api from "@/api/meetings";
import type { Contact, Meeting } from "@/types/meetings";

// Saves run one at a time, newest state last, so quick taps in a meeting
// never write over each other.
let chain: Promise<unknown> = Promise.resolve();

export const useMeetingsStore = defineStore("meetings", {
  state: (): { items: Meeting[]; contacts: Contact[]; loaded: boolean } => ({
    items: [],
    contacts: [],
    loaded: false,
  }),
  getters: {
    byId: (state) => (id: string) => state.items.find((m) => m.id === id),
    takenIds: (state) => state.items.map((m) => m.id),
  },
  actions: {
    async load(force = false) {
      if (this.loaded && !force) return;
      const [items, contacts] = await Promise.all([api.list(), api.loadContacts()]);
      this.items = items;
      this.contacts = contacts;
      this.loaded = true;
    },
    add(m: Meeting) {
      this.items.unshift(m);
      return this.persist(m.id);
    },
    /** Swaps in an updated meeting (the logic functions return new objects) and saves it. */
    replace(next: Meeting) {
      const i = this.items.findIndex((m) => m.id === next.id);
      if (i >= 0) this.items[i] = next;
      else this.items.unshift(next);
      return this.persist(next.id);
    },
    persist(id: string): Promise<void> {
      const run = chain.then(async () => {
        const m = this.items.find((x) => x.id === id);
        if (m) await api.save(JSON.parse(JSON.stringify(m)));
      });
      chain = run.catch(() => undefined);
      return run;
    },
    async remove(id: string) {
      await chain;
      await api.remove(id);
      this.items = this.items.filter((m) => m.id !== id);
    },
    setContacts(book: Contact[]) {
      this.contacts = book;
      const run = chain.then(() => api.saveContacts(JSON.parse(JSON.stringify(book))));
      chain = run.catch(() => undefined);
      return run;
    },
  },
});
