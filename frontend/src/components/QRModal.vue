<template>
    <Dialog v-model:visible="visible" header="QR Code" modal>
        <div class="qr-code-container">
            <Qrcode :value="code" :size="200" />
            <div class="qr-code-actions">
                <Button label="Close" @click="close" />
            </div>
        </div>
    </Dialog>
</template>
<script>
import Qrcode from 'qrcode.vue'
export default {
    name: 'QRModal',

    components: {
        Qrcode
    },

    data() {
        return {
            visible: false,
            code: null
        }
    },

    methods: {
        open(code) {
            this.code = code
            this.visible = true
        },

        close() {
            this.visible = false
        }
    }
}
</script>

<style lang="scss" scoped>
.qr-code-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    min-width: 300px;
    gap: 1rem;
}
.qr-code-actions {
    display: flex;
    gap: 0.5rem;
}
</style>
