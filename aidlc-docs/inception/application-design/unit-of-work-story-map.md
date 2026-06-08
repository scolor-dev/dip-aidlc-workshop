# ユーザーストーリー × ユニット対応表

[stories.md](../user-stories/stories.md) で定義した全15ストーリーは、いずれも「Backend APIが業務ロジック・データを提供し、Frontend WebがUIとして提示する」という構造を持つため、**両ユニットにまたがって実現されます**。各ストーリーがどちらのユニットでどの論理モジュール（機能軸）として実装されるかを以下に示します。

凡例: `✓` = そのユニットで実装が必要

---

## 学生向けストーリー

| ストーリーID | タイトル | 優先度 | Backend API（モジュール） | Frontend Web（モジュール） |
|---|---|---|---|---|
| US-S1 | 学生アカウント登録・ログイン | Must | ✓ Auth | ✓ Auth |
| US-S2 | 学生プロフィール作成・編集 | Must | ✓ StudentProfile | ✓ StudentProfile |
| US-S3 | 求人検索 | Must | ✓ Search | ✓ Search |
| US-S4 | おすすめ求人の表示 | Should | ✓ Recommendation | ✓ Recommendation（Search画面に統合表示） |
| US-S5 | 求人詳細閲覧 | Must | ✓ CompanyJob | ✓ Search（詳細画面はSearch機能から遷移） |
| US-S6 | 求人への応募 | Must | ✓ Application（StudentProfile, Notificationと連携） | ✓ Application |
| US-S7 | 応募状況の確認 | Must | ✓ Application | ✓ Application |
| US-S8 | 通知の確認 | Should | ✓ Notification | ✓ Notification |

## 企業向けストーリー

| ストーリーID | タイトル | 優先度 | Backend API（モジュール） | Frontend Web（モジュール） |
|---|---|---|---|---|
| US-C1 | 企業アカウント登録・ログイン | Must | ✓ Auth | ✓ Auth |
| US-C2 | 企業プロフィール作成・編集 | Must | ✓ CompanyJob | ✓ CompanyJob |
| US-C3 | 求人情報の登録 | Must | ✓ CompanyJob | ✓ CompanyJob |
| US-C4 | 求人情報の編集・公開停止 | Must | ✓ CompanyJob | ✓ CompanyJob |
| US-C5 | 応募者一覧の閲覧 | Must | ✓ Application | ✓ Application |
| US-C6 | 応募者プロフィールの閲覧 | Must | ✓ Application, StudentProfile | ✓ Application |
| US-C7 | 選考ステータスの更新 | Must | ✓ Application（Notificationと連携） | ✓ Application |

---

## カバレッジ確認

- **総ストーリー数**: 15件（Must: 12件、Should: 3件、Could: 0件）
- **割り当て状況**: 全15ストーリーが Backend API ユニット・Frontend Web ユニットの両方に明確に割り当てられていることを確認しました（未割り当てのストーリーはありません）
- **モジュール網羅性**: Backend API・Frontend Webともに、7つの論理モジュール（機能軸）すべてが、少なくとも1つ以上のストーリーに対応していることを確認しました
  - Auth: US-S1, US-C1
  - StudentProfile: US-S2（およびUS-C6での参照）
  - CompanyJob: US-C2, US-C3, US-C4（およびUS-S5での参照）
  - Search: US-S3（およびUS-S5の遷移元）
  - Recommendation: US-S4
  - Application: US-S6, US-S7, US-C5, US-C6, US-C7
  - Notification: US-S8（およびUS-S6, US-C7との連携）

この対応関係は [application-design.md](application-design.md) §7 のトレーサビリティ表と一貫しており、矛盾は見つかりませんでした。
