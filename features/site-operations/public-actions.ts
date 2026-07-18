"use server"
import { createMySupportRequest,createSupportRequest,unsubscribeEmail } from "@/lib/api/site-operations"
import { getCustomerToken } from "@/lib/auth/customer-session"
export async function submitSupportRequestAction(input:{name:string;email:string;phone:string;category:string;message:string;claimed_order_number?:string}){const token=await getCustomerToken();return token?createMySupportRequest(token,input):createSupportRequest(input)}
export async function unsubscribeEmailAction(token:string){return unsubscribeEmail(token)}
