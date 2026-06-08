import { delay } from '@/api/mock/delay'
import { notifications } from '@/api/mock/db'

export const EVENT_LABELS = {
  NewApplicationReceived: '新しい応募がありました',
  ApplicationStatusChanged: '選考ステータスが更新されました',
}

function describe(notification) {
  switch (notification.eventType) {
    case 'NewApplicationReceived':
      return `「${notification.context?.jobTitle ?? ''}」に${notification.context?.studentName ?? '学生'}さんから応募がありました。`
    case 'ApplicationStatusChanged': {
      const statusLabel = { Applied: '応募済み', InReview: '選考中', Offered: '内定', Rejected: '不採用', Withdrawn: '辞退' }[
        notification.context?.toStatus
      ]
      return `「${notification.context?.jobTitle ?? ''}」の選考ステータスが「${statusLabel ?? notification.context?.toStatus}」に変更されました。`
    }
    default:
      return EVENT_LABELS[notification.eventType] ?? '通知があります。'
  }
}

// Backend API: GET /me/notifications 相当（US-S8）
export async function getMyNotifications(accountId) {
  await delay()

  return notifications
    .filter((n) => n.targetUserId === accountId)
    .map((n) => ({ ...n, message: describe(n) }))
    .sort((a, b) => new Date(b.createdAt) - new Date(a.createdAt))
}

// Backend API: PATCH /notifications/{notificationId}/read 相当
export async function markAsRead(notificationId) {
  await delay()
  const notification = notifications.find((n) => n.id === notificationId)
  if (notification) {
    notification.isRead = true
  }
  return notification ? { ...notification } : null
}

// ヘッダーの未読バッジ表示用（軽量な件数取得）
export async function getUnreadCount(accountId) {
  await delay(80, 160)
  return notifications.filter((n) => n.targetUserId === accountId && !n.isRead).length
}
