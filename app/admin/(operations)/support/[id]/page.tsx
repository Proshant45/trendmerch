import { PageHeader } from "@/components/admin/page-header"
import { SupportRequestManager } from "@/features/site-operations/support-request-manager"
import { getSupportRequest } from "@/lib/api/site-operations"
import { requireAdminToken } from "@/lib/auth/session"
import { listUsers } from "@/lib/api/admin"
export default async function Page({params}:{params:Promise<{id:string}>}){const {id}=await params;const token=await requireAdminToken();const [request,users]=await Promise.all([getSupportRequest(token,id),listUsers(token,{status:"active"})]);return <><PageHeader title={request.reference_number} description={`${request.category} support from ${request.name}`}/><div className="p-4 sm:p-6"><SupportRequestManager request={request} users={users.filter(user=>user.permissions?.includes("support.manage"))}/></div></>}
