<script setup lang="ts">
import { computed, ref } from 'vue';
import Layout from '../components/Layout.vue';
import { useI18n } from '../i18n';

const props = defineProps<{
    copy: Record<string, string>;
    endpoint: string;
    body: string;
}>();

const { t } = useI18n();

const tab = ref('claude-code');

// Same clients and snippets as the main site's guide; claude-desktop shows steps instead of a file.
const tabs = computed(() => {
    const url = props.endpoint;
    return [
        { key: 'claude-code', label: 'Claude Code', file: '', code: `claude mcp add --transport http portfolio ${url}` },
        { key: 'claude-desktop', label: 'Claude Desktop', file: '', code: url },
        { key: 'cursor', label: 'Cursor', file: '.cursor/mcp.json', code: JSON.stringify({ mcpServers: { portfolio: { url } } }, null, 2) },
        { key: 'vscode', label: 'VS Code', file: '.vscode/mcp.json', code: JSON.stringify({ servers: { portfolio: { type: 'http', url } } }, null, 2) },
        { key: 'codex', label: 'Codex', file: '~/.codex/config.toml', code: `[mcp_servers.portfolio]\nurl = "${url}"` },
        { key: 'gemini-cli', label: 'Gemini CLI', file: '~/.gemini/settings.json', code: JSON.stringify({ mcpServers: { portfolio: { httpUrl: url } } }, null, 2) },
    ];
});

const current = computed(() => tabs.value.find((item) => item.key === tab.value)!);
</script>

<template>
    <Layout>
        <h1 class="text-4xl text-ink-50 sm:text-5xl">{{ copy.title }}</h1>
        <p class="mt-4 max-w-[60ch] text-lg text-ink-300">{{ copy.sub }}</p>
        <p class="mt-4 max-w-[60ch] font-mono text-sm text-amber-400">{{ t('mcpNote') }}</p>

        <section class="mt-12 border-t border-ink-800 pt-12">
            <h2 class="text-xl text-ink-100">{{ copy.setup_title }}</h2>
            <p class="mt-2 font-mono text-xs text-ink-400">{{ copy.setup_note }}</p>

            <div class="mt-4 flex flex-wrap gap-2">
                <button
                    v-for="item in tabs"
                    :key="item.key"
                    type="button"
                    :class="tab === item.key ? 'border-amber-500 text-amber-400' : 'border-ink-800 text-ink-300 hover:border-ink-600'"
                    class="rounded-full border px-3 py-1 text-sm"
                    @click="tab = item.key"
                >
                    {{ item.label }}
                </button>
            </div>

            <div class="mt-6">
                <ol v-if="current.key === 'claude-desktop'" class="mb-3 list-inside list-decimal space-y-1 text-ink-300">
                    <li>{{ copy.desktop_step_1 }}</li>
                    <li>{{ copy.desktop_step_2 }}</li>
                    <li>{{ copy.desktop_step_3 }}</li>
                </ol>
                <p v-if="current.file" class="mb-2 font-mono text-xs text-ink-400">{{ current.file }}</p>
                <pre class="overflow-x-auto rounded-xl border border-ink-800 bg-ink-900/70 p-4 font-mono text-sm text-ink-100"><code>{{ current.code }}</code></pre>
            </div>
        </section>

        <!-- Sanitized HTML from the main site's export. -->
        <article v-if="body" class="readme mt-12 border-t border-ink-800 pt-12" v-html="body" />
    </Layout>
</template>
