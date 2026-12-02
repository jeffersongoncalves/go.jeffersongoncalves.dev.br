<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import Layout from '../../components/Layout.vue';
import { useI18n } from '../../i18n';
import type { Category, Project } from '../../types';

const props = defineProps<{
    heading: string;
    lede: string;
    sections: { category: string; anchor: string; items: Project[] }[];
    categories: Category[];
}>();

const { t, url, title, categoryLabel } = useI18n();
const search = ref('');

const visible = computed(() => {
    const needle = search.value.trim().toLowerCase();
    return props.sections.map((section) => ({
        ...section,
        items: needle ? section.items.filter((item) => `${item.name} ${title(item)}`.toLowerCase().includes(needle)) : section.items,
    }));
});
</script>

<template>
    <Layout>
        <h1 class="text-4xl text-ink-50 sm:text-5xl">{{ heading }}</h1>
        <p class="mt-4 max-w-2xl text-lg text-ink-300">{{ lede }}</p>

        <div class="mt-6 flex flex-wrap items-center gap-3">
            <input
                v-model="search"
                type="search"
                :placeholder="t('filterLinks')"
                :aria-label="t('filterLinks')"
                class="w-full max-w-sm rounded-lg border border-ink-800 bg-ink-900 px-4 py-2 text-ink-100 placeholder:text-ink-600 focus:border-amber-500 focus:outline-none"
            />
            <a v-for="section in sections" :key="section.anchor" :href="`#${section.anchor}`" class="text-sm text-ink-300 hover:text-amber-400">
                {{ categoryLabel(categories, section.category) }}
            </a>
        </div>

        <section v-for="section in visible" :id="section.anchor" :key="section.anchor" class="mt-12 scroll-mt-20">
            <h2 class="text-2xl text-ink-100">
                {{ categoryLabel(categories, section.category) }}
                <span class="ml-2 font-mono text-sm text-ink-400">{{ section.items.length }}</span>
            </h2>
            <div v-if="section.items.length" class="mt-5 grid gap-4 md:grid-cols-2">
                <article v-for="item in section.items" :key="item.id" class="rounded-xl border border-ink-800 bg-ink-900/50 p-5 transition hover:border-amber-500/40">
                    <Link :href="url(`/links/${item.slug}`)" class="font-semibold break-all text-ink-100 hover:text-amber-400">{{ item.name }}</Link>
                    <p v-if="title(item)" class="mt-2 line-clamp-2 text-sm text-ink-300">{{ title(item) }}</p>
                </article>
            </div>
            <p v-else class="mt-5 text-ink-400">{{ t('noResults') }}</p>
        </section>
    </Layout>
</template>
