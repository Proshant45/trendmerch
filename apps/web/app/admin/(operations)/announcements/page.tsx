import { PageHeader } from "@/components/admin/page-header"
import { AnnouncementManager } from "@/features/site-operations/announcement-manager"
import { listAnnouncements } from "@/lib/api/site-operations"
import { requireAdminToken } from "@/lib/auth/session"
export default async function Page(){const items=await listAnnouncements(await requireAdminToken());return <><PageHeader title="Announcements" description="Manage ordered, scheduled messages shown above storefront navigation."/><div className="p-4 sm:p-6"><AnnouncementManager initial={items}/></div></>}
