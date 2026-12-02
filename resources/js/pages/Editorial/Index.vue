<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import Layout from '../../components/Layout.vue';
import Pager from '../../components/Pager.vue';
import { useI18n } from '../../i18n';
import type { Paginator, Project } from '../../types';

const props = defineProps<{ section: string; heading: string; lede: string; posts: Paginator<Project> }>();

const { t, url, title, date } = useI18n();
const feed = url(`/${props.section}/feed`);
</script>

<template>
    <Layout>
        <Head>
            <link rel="alternate" type="application/rss+xml" :title="heading" :href="feed" />
        </Head>

        <h1 class="text-4xl text-ink-50 sm:text-5xl">{{ heading }}</h1>
        <p class="mt-4 max-w-2xl text-lg text-ink-300">{{ lede }}</p>
        <a :href="feed" class="mt-4 inline-block font-mono text-xs text-ink-400 hover:text-amber-400">{{ t('feed') }} ↗</a>

        <div v-if="posts.data.length" class="mt-10 divide-y divide-ink-800 border-y border-ink-800">
            <article v-for="post in posts.data" :key="post.id" class="py-5">
                <Link :href="url(`/${section}/${post.slug}`)" class="text-lg text-ink-100 hover:text-amber-400">{{ post.name }}</Link>
                <p v-if="title(post) && title(post) !== post.name" class="mt-1 line-clamp-2 text-sm text-ink-300">{{ title(post) }}</p>
                <time v-if="post.published_at" :datetime="post.published_at" class="mt-2 block font-mono text-xs text-ink-400">
                    {{ date(post.published_at) }}
                </time>
            </article>
        </div>
        <p v-else class="mt-16 text-center text-ink-400">{{ t('noPosts') }}</p>

        <Pager :paginator="posts" />
    </Layout>
</template>
