<script setup>
defineProps({
  student: {
    type: Object,
    required: true,
  },
})

defineEmits(['close'])
</script>

<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal">
      <div class="page-header">
        <h2>{{ student.name }}</h2>
        <button type="button" class="btn btn--ghost" @click="$emit('close')">閉じる</button>
      </div>

      <p class="muted">{{ student.university }} {{ student.grade }} ／ {{ student.email }}</p>

      <h3>自己紹介</h3>
      <p>{{ student.selfIntroduction || '(未入力)' }}</p>

      <h3>スキル・経験</h3>
      <div v-if="student.skills.length">
        <span v-for="skill in student.skills" :key="skill" class="tag">{{ skill }}</span>
      </div>
      <p v-else class="muted">(未入力)</p>

      <h3>希望条件</h3>
      <ul>
        <li>業界: {{ student.desiredConditions?.industry || '未設定' }}</li>
        <li>職種: {{ student.desiredConditions?.jobType || '未設定' }}</li>
        <li>勤務地: {{ student.desiredConditions?.location || '未設定' }}</li>
      </ul>
    </div>
  </div>
</template>
