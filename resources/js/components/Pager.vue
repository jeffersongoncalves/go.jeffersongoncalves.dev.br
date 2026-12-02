<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { useI18n } from '../i18n';
import type { Paginator } from '../types';

defineProps<{ paginator: Paginator<unknown> }>();

const { t } = useI18n();
</script>

<template>
    <nav v-if="paginator.last_page > 1" class="mt-10 flex items-center justify-between text-sm">
        <Link
            v-if="paginator.prev_page_url"
            :href="paginator.prev_page_url"
            preserve-scroll
            class="rounded-lg border border-ink-800 px-4 py-2 hover:border-amber-500/50"
        >
            ← {{ t('previous') }}
        </Link>
        <span v-else />
        <span class="text-ink-400">{{ t('page', { page: paginator.current_page, last: paginator.last_page }) }}</span>
        <Link
            v-if="paginator.next_page_url"
            :href="paginator.next_page_url"
            preserve-scroll
            class="rounded-lg border border-ink-800 px-4 py-2 hover:border-amber-500/50"
        >
            {{ t('next') }} →
        </Link>
    </nav>
</template>
