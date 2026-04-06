<template>
    <LoadingOverlay :show="$store.isLoading" />
    <router-view></router-view>
    <Toast position="top-center" group="tc">
        <template #container="slotProps">
            <div class="alert-toast">
                <i :class="slotProps.message.icon"></i>
                <span>{{ slotProps.message.summary }}</span>
            </div>
        </template>
    </Toast>
    <Toast position="bottom-right" group="br" />
    <ConfirmDialog />
</template>
<script>
export default {
    name: 'App',

    async mounted() {
        this.$toastify.initialize()
        this.$alert.initialize()
        this.$store.screenLoading(false)
    }
}
</script>
