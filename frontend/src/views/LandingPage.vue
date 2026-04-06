<template>
    <div class="landing-page">
        <Card class="card-container">
            <template #title>
                <div class="p-inputgroup">
                    <label for="code">รหัสสินค้า</label>
                    <InputMask
                        v-model="value"
                        mask="*****-*****-*****-*****-*****-*****"
                        placeholder="xxxxx-xxxxx-xxxxx-xxxxx-xxxxx-xxxxx"
                        size="small"
                        class="input-field"
                        @keypress.enter="addProduct"
                    />
                    <Button label="ADD" size="small" @click="addProduct" />
                </div>
            </template>
            <template #content>
                <DataTable
                    :value="products"
                    size="small"
                    scrollHeight="360px"
                    scrollable
                    showGridlines
                    tableStyle="min-width: 40rem; "
                >
                    <Column field="id" header="ID" style="width: 10%" header-class="table-header"></Column>
                    <Column field="code" header="รหัสสินค้า (36 หลัก)" header-class="table-header">
                        <template #body="slotProps">
                            {{ formatCode(slotProps.data.code) }}
                        </template>
                    </Column>
                    <Column field="view" header="View" style="width: 15%" header-class="table-header">
                        <template #body="slotProps">
                            <div class="btn-action view" @click="$refs.qrModal.open(slotProps.data.code)">
                                <i class="pi pi-qrcode"></i>
                                View QR
                            </div>
                        </template>
                    </Column>
                    <Column field="delete" header="Delete" style="width: 12%" header-class="table-header">
                        <template #body="slotProps">
                            <div class="btn-action delete" @click="deleteProduct(slotProps.data)">
                                <i class="pi pi-trash"></i>
                                Delete
                            </div>
                        </template>
                    </Column>
                    <template #empty>
                        <div class="empty-state">
                            <i class="pi pi-info-circle" style="font-size: 2rem; margin-bottom: 0.5rem"></i>
                            <span>ไม่พบข้อมูลสินค้า กรุณาเพิ่มสินค้าด้วยรหัสสินค้า 36 หลัก</span>
                        </div>
                    </template>
                </DataTable>
            </template>
        </Card>
    </div>

    <QRModal ref="qrModal" />
</template>
<script>
export default {
    name: 'LandingPage',

    data() {
        return {
            products: [],
            value: null,
            visible: true
        }
    },

    async mounted() {
        await this.fetchProducts()
    },

    methods: {
        async fetchProducts() {
            try {
                const res = await this.$api.getProducts()
                this.products = res.data.data ?? []
            } catch {
                this.$toastify.error('แจ้งเตือน', 'ไม่สามารถโหลดข้อมูลสินค้าได้')
            }
        },

        async deleteProduct(data) {
            const msg = `คุณต้องการลบข้อมูลรหัสสินค้า ${data.code} หรือไม่?`
            const result = await this.$alert.delete('แจ้งเตือน', msg)
            if (!result) return
            try {
                await this.$api.deleteProduct(data.id)
                this.products = this.products.filter((product) => product.id !== data.id)
            } catch {
                this.$toastify.error('แจ้งเตือน', 'ไม่สามารถลบข้อมูลสินค้าได้')
            }
        },

        async addProduct() {
            this.value = this.value.replace(/-/g, '')
            const test = /^[A-Z0-9]+$/.test(this.value)
            const exist = this.products.some((product) => product.code === this.value)
            if (!this.value || this.value.length !== 30) {
                this.$toastify.error('แจ้งเตือน', 'กรุณากรอกรหัสสินค้าให้ครบ 30 หลัก')
                return
            }
            if (!test) {
                this.$toastify.error('แจ้งเตือน', 'กรุณากรอกรหัสสินค้าให้ถูกต้อง\n(A-Z และ 0-9 เท่านั้น)')
                return
            }
            if (exist) {
                this.$toastify.error('แจ้งเตือน', 'รหัสสินค้านี้มีอยู่แล้วในระบบ')
                return
            }
            try {
                const res = await this.$api.createProduct({ code: this.value })
                this.products.unshift(res.data.data)
                this.value = null
            } catch (err) {
                const msg = err?.response?.data?.message ?? 'ไม่สามารถเพิ่มสินค้าได้'
                this.$toastify.error('แจ้งเตือน', msg)
            }
        },

        formatCode(code) {
            return code.replace(/(.{5})/g, '$1-').slice(0, -1)
        }
    }
}
</script>
<style lang="scss" scoped>
.landing-page {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100vh;
    background-color: #f5f5f5;

    .card-container {
        overflow-y: auto;
    }
    .btn-action {
        display: flex;
        align-items: center;
        justify-content: center;
        height: 24px;
        color: #fff;
        border-radius: 4px;
        font-size: 12px;
        cursor: pointer;
        user-select: none;
        transition: background-color 0.1s ease;
        i {
            color: #fff;
            font-size: 10px;
            margin-right: 4px;
        }

        &.view {
            background-color: #007bff;

            &:hover {
                background-color: #0056b3;
            }

            &:active {
                background-color: #004085;
            }
        }

        &.delete {
            background-color: #dc3545;

            &:hover {
                background-color: #c82333;
            }

            &:active {
                background-color: #bd2130;
            }
        }
    }

    .p-inputgroup {
        display: flex;
        align-items: center;
        gap: 8px;

        label {
            font-size: 18px;
        }

        .input-field {
            flex: 1;
        }
    }
}

.empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    color: #888;
    padding: 2rem;

    span {
        margin-top: 0.5rem;
        font-size: 16px;
    }
}
</style>
