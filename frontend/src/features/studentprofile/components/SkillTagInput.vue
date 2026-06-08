<script setup>
import { ref } from 'vue'

const props = defineProps({
  modelValue: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['update:modelValue'])

const draft = ref('')

function addSkill() {
  const value = draft.value.trim()
  if (!value || props.modelValue.includes(value)) {
    draft.value = ''
    return
  }
  emit('update:modelValue', [...props.modelValue, value])
  draft.value = ''
}

function removeSkill(skill) {
  emit('update:modelValue', props.modelValue.filter((s) => s !== skill))
}
</script>

<template>
  <div class="skill-input">
    <div class="skill-input__tags">
      <span v-for="skill in modelValue" :key="skill" class="tag skill-tag">
        {{ skill }}
        <button type="button" class="skill-tag__remove" @click="removeSkill(skill)" aria-label="削除">×</button>
      </span>
      <span v-if="modelValue.length === 0" class="muted">スキルが未登録です</span>
    </div>
    <div class="skill-input__row">
      <input
        v-model="draft"
        type="text"
        placeholder="スキルを入力してEnterで追加（例: JavaScript）"
        @keydown.enter.prevent="addSkill"
      />
      <button type="button" class="btn btn--secondary" @click="addSkill">追加</button>
    </div>
  </div>
</template>

<style scoped>
.skill-input__tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  margin-bottom: 0.5rem;
  min-height: 1.6rem;
}

.skill-tag {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
}

.skill-tag__remove {
  border: none;
  background: none;
  cursor: pointer;
  color: var(--color-text-muted);
  font-size: 0.85rem;
  line-height: 1;
  padding: 0;
}

.skill-input__row {
  display: flex;
  gap: 0.5rem;
}

.skill-input__row input {
  flex: 1;
  padding: 0.5rem 0.6rem;
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  font-size: 0.9rem;
}
</style>
