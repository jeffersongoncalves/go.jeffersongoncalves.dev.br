<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import Layout from '../components/Layout.vue';
import ProjectCard from '../components/ProjectCard.vue';
import { useI18n } from '../i18n';
import type { Category, Project, SiteStats } from '../types';

const props = defineProps<{
    copy: { os: Record<string, string>; common: Record<string, string>; home: { sponsors_body: string } };
    stats: SiteStats;
    top: Project[];
    categories: Category[];
    sponsorsUrl: string;
}>();

const { url, locale } = useI18n();

const levels = ['bg-ink-850', 'bg-amber-900/70', 'bg-amber-700/80', 'bg-amber-500/90', 'bg-amber-400'];

function formatted(value: number, decimals = 0): string {
    return new Intl.NumberFormat(locale.value.replace('_', '-'), {
        minimumFractionDigits: decimals,
        maximumFractionDigits: decimals,
    }).format(value);
}

function label(key: string): string {
    return props.copy.os[key.replace(/^os\./, '')] ?? key;
}

function byTopic(topic: string) {
    router.get(url('/projects'), { topic, source: 'all' });
}
</script>

<template>
    <Layout>
        <h1 class="text-4xl text-ink-50 sm:text-5xl">
            {{ copy.os.page_title }}<br />
            <span class="text-ink-300">{{ copy.os.page_title_2 }}</span>
        </h1>
        <p class="mt-4 max-w-2xl text-lg text-ink-300">{{ copy.os.page_sub }}</p>

        <section class="mt-12 grid grid-cols-2 gap-4 lg:grid-cols-4">
            <div v-for="card in stats.cards" :key="card.label_key" class="rounded-xl border border-ink-800 bg-ink-900/50 p-5">
                <div class="text-3xl font-bold text-amber-400">{{ formatted(card.target, card.decimals) }}{{ card.suffix ?? '' }}</div>
                <div class="mt-1 text-sm text-ink-300">{{ label(card.label_key) }}</div>
            </div>
        </section>

        <section v-if="stats.contributions.cells.length" class="mt-16">
            <div class="mb-5 flex flex-wrap items-end justify-between gap-4">
                <h2 class="text-2xl text-ink-100">
                    {{ copy.os.contributions }}<br />
                    <span class="text-ink-300">{{ formatted(stats.contributions.total) }} {{ copy.os.contributions_2 }}</span>
                </h2>
                <div class="flex items-center gap-1.5 font-mono text-xs text-ink-400" aria-hidden="true">
                    <span>{{ copy.common.less }}</span>
                    <span v-for="(level, index) in levels" :key="index" :class="level" class="size-3 rounded-sm" />
                    <span>{{ copy.common.more }}</span>
                </div>
            </div>
            <div class="overflow-x-auto">
                <!-- Cells come column-major, seven days per column. -->
                <div
                    class="grid w-max grid-flow-col grid-rows-7 gap-[3px]"
                    role="img"
                    :aria-label="`${formatted(stats.contributions.total)} ${copy.os.contributions_2}`"
                >
                    <span v-for="(cell, index) in stats.contributions.cells" :key="index" :class="levels[cell] ?? levels[0]" class="size-3 rounded-sm" />
                </div>
            </div>
        </section>

        <section class="mt-16">
            <h2 class="text-2xl text-ink-100">{{ copy.os.top_repos }}</h2>
            <div class="mt-5 grid gap-4 md:grid-cols-2">
                <ProjectCard v-for="project in top" :key="project.id" :project :categories @topic="byTopic" />
            </div>
            <div class="mt-8 text-center">
                <Link :href="url('/projects')" class="font-mono text-sm text-amber-400 hover:underline">
                    {{ copy.os.view_all_repos.replace(':count', formatted(stats.repos)) }}
                </Link>
            </div>
        </section>

        <section class="mt-16 grid gap-8 border-t border-ink-800 pt-12 lg:grid-cols-12 lg:items-end">
            <div class="lg:col-span-7">
                <h2 class="text-2xl text-ink-100">
                    {{ copy.os.sponsors_count }}
                    <template v-if="stats.public_sponsors > 0"><br /><span class="text-ink-300">{{ copy.os.sponsors_count_2 }}</span></template>
                </h2>
                <p class="mt-4 max-w-[60ch] text-ink-300">{{ copy.home.sponsors_body }}</p>
            </div>
            <div class="flex flex-wrap gap-3 lg:col-span-5 lg:justify-end">
                <Link :href="url('/sponsors')" class="rounded-lg bg-amber-500 px-5 py-2.5 font-medium text-ink-950 hover:bg-amber-400">{{ copy.os.view_tiers }}</Link>
                <a :href="sponsorsUrl" target="_blank" rel="noopener" class="rounded-lg border border-ink-800 px-5 py-2.5 text-ink-200 hover:border-amber-500/50">
                    GitHub Sponsors ↗
                </a>
            </div>
        </section>
    </Layout>
</template>
