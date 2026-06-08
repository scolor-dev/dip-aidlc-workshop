// メモリ上のシードデータ（モックDB）。
// フィールド構成は Backend の domain-entities.md に準拠する。
// ページをリロードすると初期状態に戻る（モックのため永続化しない）。

let nextId = 100

function generateId(prefix) {
  nextId += 1
  return `${prefix}-${nextId}`
}

export const accounts = [
  { id: 'acc-s1', accountType: 'Student', email: 'student1@example.com', password: 'password1', createdAt: '2026-04-01T09:00:00Z' },
  { id: 'acc-s2', accountType: 'Student', email: 'student2@example.com', password: 'password1', createdAt: '2026-04-02T09:00:00Z' },
  { id: 'acc-c1', accountType: 'Company', email: 'company1@example.com', password: 'password1', createdAt: '2026-03-01T09:00:00Z' },
  { id: 'acc-c2', accountType: 'Company', email: 'company2@example.com', password: 'password1', createdAt: '2026-03-02T09:00:00Z' },
]

export const studentProfiles = [
  {
    id: 'sp-1',
    accountId: 'acc-s1',
    basicInfo: { name: '山田 太郎', university: '青葉大学', grade: '3年' },
    selfIntroduction: 'Webサービスの企画・開発に興味があります。チームでの開発経験を積みたいです。',
    skills: ['JavaScript', 'Vue.js', 'デザイン思考'],
    desiredConditions: { industry: 'IT・Web', jobType: 'エンジニア', location: '東京' },
    updatedAt: '2026-05-01T10:00:00Z',
  },
  {
    id: 'sp-2',
    accountId: 'acc-s2',
    basicInfo: { name: '', university: '', grade: '' },
    selfIntroduction: '',
    skills: [],
    desiredConditions: { industry: '', jobType: '', location: '' },
    updatedAt: null,
  },
]

export const companyProfiles = [
  {
    id: 'cp-1',
    accountId: 'acc-c1',
    companyName: '株式会社グリーンテック',
    businessDescription: '農業×ITをテーマにしたSaaSプロダクトの開発・運営を行っています。',
    culture: '少人数のチームで裁量を持って働ける環境です。週1回の全体ミーティングを大切にしています。',
    size: '従業員 35名',
    updatedAt: '2026-04-10T10:00:00Z',
  },
  {
    id: 'cp-2',
    accountId: 'acc-c2',
    companyName: 'ブルースカイデザイン株式会社',
    businessDescription: 'ブランディング・UI/UXデザインを中心に企業の課題解決を支援しています。',
    culture: 'デザインを軸にしたものづくりが好きなメンバーが集まっています。',
    size: '従業員 18名',
    updatedAt: '2026-04-12T10:00:00Z',
  },
]

export const jobPostings = [
  {
    id: 'job-1',
    companyId: 'cp-1',
    jobType: 'Webエンジニア（インターン）',
    description: '農業データ可視化SaaSのフロントエンド開発を担当いただきます。Vue.jsを使った画面実装が中心です。',
    conditions: { salary: '時給1,200円〜', workingHours: '週2日〜、1日4時間〜', requiredSkills: ['HTML/CSS', 'JavaScript'] },
    location: '東京都（リモート可）',
    status: 'Open',
    createdAt: '2026-04-15T09:00:00Z',
    updatedAt: '2026-04-15T09:00:00Z',
  },
  {
    id: 'job-2',
    companyId: 'cp-1',
    jobType: 'データ分析インターン',
    description: '農地データの分析・レポート作成を通じて、プロダクト改善の提案を行っていただきます。',
    conditions: { salary: '時給1,300円〜', workingHours: '週3日〜', requiredSkills: ['Excel', '統計の基礎知識'] },
    location: '東京都',
    status: 'Open',
    createdAt: '2026-04-18T09:00:00Z',
    updatedAt: '2026-04-18T09:00:00Z',
  },
  {
    id: 'job-3',
    companyId: 'cp-2',
    jobType: 'UI/UXデザインインターン',
    description: 'クライアントワークのUI設計補助、デザインシステムの整備をお任せします。',
    conditions: { salary: '時給1,250円〜', workingHours: '週2日〜', requiredSkills: ['Figma', 'デザインへの興味'] },
    location: '大阪府（リモート可）',
    status: 'Open',
    createdAt: '2026-04-20T09:00:00Z',
    updatedAt: '2026-04-20T09:00:00Z',
  },
  {
    id: 'job-4',
    companyId: 'cp-2',
    jobType: 'マーケティングインターン',
    description: 'SNS運用やイベント企画など、ブランド認知拡大のための施策を一緒に考えます。',
    conditions: { salary: '時給1,150円〜', workingHours: '週1日〜', requiredSkills: ['SNS運用経験歓迎'] },
    location: '大阪府',
    status: 'Open',
    createdAt: '2026-04-22T09:00:00Z',
    updatedAt: '2026-04-22T09:00:00Z',
  },
  {
    id: 'job-5',
    companyId: 'cp-1',
    jobType: 'バックエンドエンジニア（インターン）',
    description: '募集を終了した過去の求人です（公開停止のサンプル）。',
    conditions: { salary: '時給1,300円〜', workingHours: '週3日〜', requiredSkills: ['Go', 'SQL'] },
    location: '東京都',
    status: 'Closed',
    createdAt: '2026-03-01T09:00:00Z',
    updatedAt: '2026-04-01T09:00:00Z',
  },
]

export const applications = [
  {
    id: 'app-1',
    studentId: 'sp-1',
    jobId: 'job-3',
    status: 'InReview',
    statusHistory: [
      { fromStatus: null, toStatus: 'Applied', changedAt: '2026-05-05T10:00:00Z', changedBy: 'Student' },
      { fromStatus: 'Applied', toStatus: 'InReview', changedAt: '2026-05-08T11:00:00Z', changedBy: 'Company' },
    ],
    appliedAt: '2026-05-05T10:00:00Z',
  },
  {
    id: 'app-2',
    studentId: 'sp-1',
    jobId: 'job-1',
    status: 'Applied',
    statusHistory: [
      { fromStatus: null, toStatus: 'Applied', changedAt: '2026-05-10T09:30:00Z', changedBy: 'Student' },
    ],
    appliedAt: '2026-05-10T09:30:00Z',
  },
]

export const notifications = [
  {
    id: 'notif-1',
    targetUserId: 'acc-s1',
    eventType: 'ApplicationStatusChanged',
    context: { applicationId: 'app-1', jobTitle: 'UI/UXデザインインターン', toStatus: 'InReview' },
    isRead: false,
    createdAt: '2026-05-08T11:00:00Z',
  },
  {
    id: 'notif-2',
    targetUserId: 'acc-s1',
    eventType: 'ApplicationStatusChanged',
    context: { applicationId: 'app-2', jobTitle: 'Webエンジニア（インターン）', toStatus: 'Applied' },
    isRead: true,
    createdAt: '2026-05-10T09:30:00Z',
  },
]

export function findAccountByEmail(email) {
  return accounts.find((a) => a.email === email) ?? null
}

export function findAccountById(accountId) {
  return accounts.find((a) => a.id === accountId) ?? null
}

export function findStudentProfileByAccountId(accountId) {
  return studentProfiles.find((p) => p.accountId === accountId) ?? null
}

export function findCompanyProfileByAccountId(accountId) {
  return companyProfiles.find((p) => p.accountId === accountId) ?? null
}

export function findCompanyProfileById(companyId) {
  return companyProfiles.find((p) => p.id === companyId) ?? null
}

export function findJobPostingById(jobId) {
  return jobPostings.find((j) => j.id === jobId) ?? null
}

export function publishNotification({ targetUserId, eventType, context }) {
  const notification = {
    id: generateId('notif'),
    targetUserId,
    eventType,
    context,
    isRead: false,
    createdAt: new Date().toISOString(),
  }
  notifications.unshift(notification)
  return notification
}

export { generateId }
