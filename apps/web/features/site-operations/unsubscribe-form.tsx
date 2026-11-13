"use client"
import { useState,useTransition } from "react"
import { Button } from "@/components/ui/button"
import { unsubscribeEmailAction } from "./public-actions"
export function UnsubscribeForm({token}:{token:string}){const [pending,start]=useTransition();const [message,setMessage]=useState("");return <div><Button disabled={pending||Boolean(message)} onClick={()=>start(async()=>{const result=await unsubscribeEmailAction(token);setMessage(result.message)})}>{pending?"Updating…":"Unsubscribe"}</Button><p role="status" className="mt-4 text-sm text-muted-foreground">{message}</p></div>}
