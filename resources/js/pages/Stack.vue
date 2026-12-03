<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import Layout from '../components/Layout.vue';
import { useI18n } from '../i18n';
import type { StackItem } from '../types';

const props = defineProps<{
    copy: { title: string; sub: string; mine: string; groups: Record<string, string> };
    items: StackItem[];
}>();

const { url, translated } = useI18n();

// Items arrive in the main site's group order; keep the first-seen order of groups.
const groups = computed(() => {
    const byGroup = new Map<string, StackItem[]>();
    for (const item of props.items) {
        byGroup.set(item.group, [...(byGroup.get(item.group) ?? []), item]);
    }
    return [...byGroup].map(([group, items]) => ({ group, label: props.copy.groups[group] ?? group, items }));
});
</script>

<template>
    <Layout>
        <h1 class="text-4xl text-ink-50 sm:text-5xl">{{ copy.title }}</h1>
        <p class="mt-4 max-w-2xl text-lg text-ink-300">{{ copy.sub }}</p>

        <section v-for="{ group, label, items: groupItems } in groups" :key="group" class="mt-14">
            <h2 class="text-2xl text-ink-100">{{ label }}</h2>
            <div class="mt-5 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
                <article v-for="item in groupItems" :key="item.name" class="rounded-xl border border-ink-800 bg-ink-900/50 p-5">
                    <div class="flex items-baseline justify-between gap-3">
                        <h3 class="min-w-0 font-semibold break-words text-ink-100">
                            <Link v-if="item.slug" :href="url(`/projects/${item.slug}`)" class="hover:text-amber-400">{{ item.name }}</Link>
                            <a
                                v-else-if="item.packagist"
                                :href="`https://packagist.org/packages/${item.packagist}`"
                                target="_blank"
                                rel="noopener"
                                class="hover:text-amber-400"
                            >
                                {{ item.name }}
                            </a>
                            <template v-else>{{ item.name }}</template>
                        </h3>
                        <span v-if="item.version" class="shrink-0 rounded-full border border-amber-500/40 px-2 py-0.5 font-mono text-[11px] text-amber-400">
                            {{ item.version }}
                        </span>
                    </div>
                    <span v-if="item.author" class="mt-3 inline-block rounded-full bg-moss-500/15 px-2 py-0.5 text-[11px] text-moss-500">{{ copy.mine }}</span>
                    <p class="mt-3 text-sm text-ink-300">{{ translated(item.description) }}</p>
                </article>
            </div>
        </section>
    </Layout>
</template>
