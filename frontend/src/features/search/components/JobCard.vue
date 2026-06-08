<script setup>
defineProps({
  job: {
    type: Object,
    required: true,
  },
})
</script>

<template>
  <RouterLink :to="{ name: 'student-job-detail', params: { jobId: job.id } }" class="job-card card">
    <div class="job-card__header">
      <h3>{{ job.jobType }}</h3>
      <span class="muted">{{ job.companyName }}</span>
    </div>
    <p class="job-card__description">{{ job.description }}</p>
    <div class="job-card__footer">
      <span class="tag">{{ job.location }}</span>
      <span v-for="skill in job.requiredSkills" :key="skill" class="tag">{{ skill }}</span>
    </div>
  </RouterLink>
</template>

<style scoped>
.job-card {
  display: block;
  text-decoration: none;
  color: inherit;
  transition: box-shadow 0.15s ease, transform 0.15s ease;
}

.job-card:hover {
  box-shadow: 0 4px 14px rgba(47, 111, 79, 0.15);
  transform: translateY(-1px);
}

.job-card__header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.5rem;
}

.job-card__header h3 {
  margin: 0;
  font-size: 1rem;
}

.job-card__description {
  color: var(--color-text-muted);
  font-size: 0.85rem;
  margin: 0.5rem 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
