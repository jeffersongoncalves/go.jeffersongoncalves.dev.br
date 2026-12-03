<script setup lang="ts">
import Layout from '../components/Layout.vue';

defineProps<{
    copy: Record<string, string>;
    publicSponsors: number;
    channels: { key: string; sub: string; url: string }[];
}>();
</script>

<template>
    <Layout>
        <h1 class="text-4xl text-ink-50 sm:text-5xl">
            {{ copy.title_1 }}<br />
            <span class="text-ink-300">{{ copy.title_2 }}</span>
        </h1>
        <p class="mt-4 max-w-2xl text-lg text-ink-300">{{ copy.sub }}</p>
        <p v-if="publicSponsors > 0" class="mt-4 font-mono text-sm text-amber-400">{{ copy.count }}</p>

        <div class="mt-12 flex flex-col gap-4">
            <a
                v-for="channel in channels"
                :key="channel.key"
                :href="channel.url"
                target="_blank"
                rel="noopener"
                class="flex items-center justify-between rounded-xl border border-ink-800 bg-ink-900/50 p-6 transition hover:border-amber-500/40"
            >
                <div>
                    <div class="font-display text-xl text-ink-100">{{ copy[channel.key] }}</div>
                    <div class="mt-1 font-mono text-xs text-ink-400">{{ copy[channel.sub] }}</div>
                </div>
                <span class="font-mono text-ink-400">→</span>
            </a>
        </div>
    </Layout>
</template>
