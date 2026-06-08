<script setup>
import { STATUS_LABELS } from '../api'

const props = defineProps({
  status: {
    type: String,
    required: true,
  },
})

const STATUS_CLASS = {
  Applied: 'status-badge--applied',
  InReview: 'status-badge--in-review',
  Offered: 'status-badge--offered',
  Rejected: 'status-badge--rejected',
  Withdrawn: 'status-badge--withdrawn',
}

defineExpose({ label: STATUS_LABELS[props.status] ?? props.status })
</script>

<template>
  <span class="status-badge" :class="STATUS_CLASS[status]">{{ STATUS_LABELS[status] ?? status }}</span>
</template>

<style scoped>
.status-badge {
  display: inline-block;
  border-radius: 999px;
  padding: 0.2rem 0.7rem;
  font-size: 0.78rem;
  font-weight: 600;
  white-space: nowrap;
}

.status-badge--applied {
  background: #eef3fb;
  color: #2f5fa8;
}

.status-badge--in-review {
  background: #fdf3e3;
  color: #a8762f;
}

.status-badge--offered {
  background: #e9f5ee;
  color: #2f6f4f;
}

.status-badge--rejected {
  background: #fbeceb;
  color: #c4453d;
}

.status-badge--withdrawn {
  background: #eceef0;
  color: #66756f;
}
</style>
