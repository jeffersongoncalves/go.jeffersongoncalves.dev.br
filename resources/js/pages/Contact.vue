<script setup lang="ts">
import Layout from '../components/Layout.vue';

defineProps<{
    copy: Record<string, string>;
    email: string;
    github: string;
    social: { name: string; url: string }[];
}>();
</script>

<template>
    <Layout>
        <h1 class="text-4xl text-ink-50 sm:text-5xl">{{ copy.title }}</h1>
        <p class="mt-4 max-w-2xl text-lg text-ink-300">{{ copy.sub }}</p>

        <section class="mt-12 grid gap-6 md:grid-cols-2">
            <div class="flex flex-col gap-3 rounded-xl border border-ink-800 bg-ink-900/50 p-6">
                <h2 class="text-xl text-ink-100">{{ copy.email_title }}</h2>
                <p class="text-ink-300">{{ copy.email_body }}</p>
                <a :href="`mailto:${email}`" class="self-start rounded-lg bg-amber-500 px-5 py-2.5 font-medium text-ink-950 hover:bg-amber-400">{{ email }}</a>
            </div>
            <div class="flex flex-col gap-3 rounded-xl border border-ink-800 bg-ink-900/50 p-6">
                <h2 class="text-xl text-ink-100">{{ copy.issues_title }}</h2>
                <p class="text-ink-300">{{ copy.issues_body }}</p>
                <a :href="github" target="_blank" rel="noopener" class="self-start rounded-lg border border-ink-800 px-5 py-2.5 text-ink-200 hover:border-amber-500/50">GitHub ↗</a>
            </div>
            <div class="flex flex-col gap-3 rounded-xl border border-ink-800 bg-ink-900/50 p-6 md:col-span-2">
                <h2 class="text-xl text-ink-100">{{ copy.social_title }}</h2>
                <p class="text-ink-300">{{ copy.social_body }}</p>
                <p class="flex flex-wrap gap-3">
                    <a
                        v-for="network in social"
                        :key="network.name"
                        :href="network.url"
                        target="_blank"
                        rel="noopener"
                        class="rounded-lg border border-ink-800 px-5 py-2.5 text-ink-200 hover:border-amber-500/50"
                    >
                        {{ network.name }} ↗
                    </a>
                </p>
            </div>
        </section>
    </Layout>
</template>
