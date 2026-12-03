<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import Layout from '../components/Layout.vue';
import { useI18n } from '../i18n';

type Localized = Record<string, string>;

defineProps<{
    copy: { about: Record<string, string>; common: Record<string, string> };
    metadata: { label: string; value: string }[];
    timeline: { year: string; title: Localized; period: Localized; desc: Localized; stack: string[]; parallel: boolean }[];
    education: { period: string; title: Localized; school: string }[];
    principles: { title: Localized; desc: Localized }[];
    githubUrl: string;
}>();

const { url, translated } = useI18n();
</script>

<template>
    <Layout>
        <h1 class="text-4xl text-ink-50 sm:text-5xl">
            {{ copy.about.title_1 }}<br />
            <span class="text-ink-300">{{ copy.about.title_2 }}</span>
        </h1>

        <section class="mt-12 grid gap-12 lg:grid-cols-12">
            <div class="lg:col-span-7">
                <p class="text-lg text-ink-200">{{ copy.about.intro }}</p>
                <p class="mt-6 text-ink-300">{{ copy.about.intro_2 }}</p>
            </div>
            <div class="rounded-xl border border-ink-800 bg-ink-900/50 p-5 lg:col-span-5">
                <div class="mb-4 font-mono text-xs text-ink-400">{{ copy.about.metadata }}</div>
                <dl class="flex flex-col gap-3 font-mono text-sm text-ink-100">
                    <div v-for="row in metadata" :key="row.label" class="flex justify-between gap-4">
                        <dt class="text-ink-500">{{ row.label }}</dt>
                        <dd class="text-right">{{ row.value }}</dd>
                    </div>
                    <div class="flex justify-between gap-4">
                        <dt class="text-ink-500">{{ copy.about.availability }}</dt>
                        <dd class="text-moss-500">{{ copy.about.open }}</dd>
                    </div>
                </dl>
            </div>
        </section>

        <section class="mt-16 grid gap-12 border-t border-ink-800 pt-12 lg:grid-cols-12">
            <div class="lg:col-span-4">
                <h2 class="text-2xl text-ink-100">
                    {{ copy.about.timeline_title }}<br />
                    {{ copy.about.timeline_title_2 }}
                </h2>
                <p class="mt-6 text-sm text-ink-300">{{ copy.about.timeline_sub }}</p>
            </div>
            <ol class="flex flex-col gap-10 lg:col-span-8">
                <li v-for="entry in timeline" :key="entry.year + translated(entry.title)" class="grid grid-cols-[4rem_1fr] gap-4">
                    <span class="font-mono text-sm text-amber-400">{{ entry.year }}</span>
                    <div>
                        <h3 class="font-semibold text-ink-100">{{ translated(entry.title) }}</h3>
                        <div class="mt-1 font-mono text-xs text-ink-400">
                            {{ translated(entry.period) }}<template v-if="entry.parallel"> · {{ copy.about.parallel }}</template>
                        </div>
                        <p class="mt-2 text-sm text-ink-300">{{ translated(entry.desc) }}</p>
                        <div class="mt-3 flex flex-wrap gap-2">
                            <span v-for="tool in entry.stack" :key="tool" class="rounded-full border border-ink-700 px-2 py-0.5 text-[11px] text-ink-300">{{ tool }}</span>
                        </div>
                    </div>
                </li>
            </ol>
        </section>

        <section class="mt-12 border-t border-ink-800 pt-12">
            <div class="mb-4 font-mono text-xs text-ink-400">{{ copy.about.education }}</div>
            <div class="grid gap-4 md:grid-cols-2">
                <div v-for="school in education" :key="school.period + school.school" class="rounded-xl border border-ink-800 bg-ink-900/50 p-5">
                    <div class="font-mono text-xs text-amber-400">{{ school.period }}</div>
                    <h4 class="mt-2 text-ink-100">{{ translated(school.title) }}</h4>
                    <p class="mt-1 text-sm text-ink-400">{{ school.school }}</p>
                </div>
            </div>
        </section>

        <section class="mt-16 border-t border-ink-800 pt-12">
            <h2 class="mb-8 text-2xl text-ink-100">{{ copy.about.principles_title }}</h2>
            <div class="grid gap-6 md:grid-cols-2">
                <div v-for="(principle, index) in principles" :key="index" class="rounded-xl border border-ink-800 bg-ink-900/50 p-5">
                    <div class="font-mono text-sm text-amber-400">{{ String(index + 1).padStart(2, '0') }}</div>
                    <h3 class="mt-3 font-semibold text-ink-100">{{ translated(principle.title) }}</h3>
                    <p class="mt-3 text-sm text-ink-300">{{ translated(principle.desc) }}</p>
                </div>
            </div>
        </section>

        <section class="mt-16 grid gap-8 border-t border-ink-800 pt-12 lg:grid-cols-12 lg:items-end">
            <div class="lg:col-span-7">
                <h2 class="text-2xl text-ink-100">{{ copy.about.cta_title }}</h2>
                <p class="mt-4 max-w-[60ch] text-ink-300">{{ copy.about.cta_body }}</p>
            </div>
            <div class="flex flex-wrap gap-3 lg:col-span-5 lg:justify-end">
                <Link :href="url('/projects')" class="rounded-lg bg-amber-500 px-5 py-2.5 font-medium text-ink-950 hover:bg-amber-400">{{ copy.common.view_projects }}</Link>
                <a :href="githubUrl" target="_blank" rel="noopener" class="rounded-lg border border-ink-800 px-5 py-2.5 text-ink-200 hover:border-amber-500/50">
                    {{ copy.common.view_github }}
                </a>
            </div>
        </section>
    </Layout>
</template>
