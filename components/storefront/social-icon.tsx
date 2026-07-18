import type { BusinessSocialLink } from "@/lib/api/site-operations";

type Platform = BusinessSocialLink["platform"];

const platformStyles: Record<Platform, string> = {
  facebook: "text-[#1877F2] hover:bg-[#1877F2]",
  instagram: "text-[#D62976] hover:bg-[#D62976]",
  tiktok: "text-[#111111] hover:bg-[#000000]",
  youtube: "text-[#FF0000] hover:bg-[#FF0000]",
  whatsapp: "text-[#128C7E] hover:bg-[#128C7E]",
};

export function SocialIcon({ platform }: { platform: Platform }) {
  const common = {
    viewBox: "0 0 24 24",
    fill: "currentColor",
    className: "size-[22px] transition-transform duration-200 ease-out group-hover:scale-105",
    "aria-hidden": true,
  } as const;

  switch (platform) {
    case "facebook":
      return <svg {...common}><path d="M13.6 22v-8.2h2.8l.4-3.2h-3.2V8.5c0-.9.3-1.6 1.7-1.6H17V4a23 23 0 0 0-2.5-.1c-2.5 0-4.2 1.5-4.2 4.3v2.4H7.5v3.2h2.8V22h3.3Z" /></svg>;
    case "instagram":
      return <svg {...common} fill="none" stroke="currentColor" strokeWidth="2"><rect x="3" y="3" width="18" height="18" rx="5" /><circle cx="12" cy="12" r="4" /><circle cx="17.4" cy="6.6" r="1" fill="currentColor" stroke="none" /></svg>;
    case "tiktok":
      return <svg {...common}><path d="M16.7 3c.4 2 1.5 3.3 3.3 3.8v3.1a8 8 0 0 1-3.2-1v6.2a6.1 6.1 0 1 1-5.3-6v3.2a3 3 0 1 0 2.1 2.8V3h3.1Z" /></svg>;
    case "youtube":
      return <svg {...common}><path d="M23.5 6.2a3 3 0 0 0-2.1-2.1C19.5 3.6 12 3.6 12 3.6s-7.5 0-9.4.5A3 3 0 0 0 .5 6.2 31 31 0 0 0 0 12a31 31 0 0 0 .5 5.8 3 3 0 0 0 2.1 2.1c1.9.5 9.4.5 9.4.5s7.5 0 9.4-.5a3 3 0 0 0 2.1-2.1A31 31 0 0 0 24 12a31 31 0 0 0-.5-5.8ZM9.6 15.6V8.4l6.3 3.6-6.3 3.6Z" /></svg>;
    case "whatsapp":
      return <svg {...common}><path d="M20.5 3.5A11.8 11.8 0 0 0 1.9 17.7L.2 24l6.5-1.7A11.8 11.8 0 0 0 24 11.8c0-3.1-1.2-6-3.5-8.3Zm-8.3 18.3c-1.8 0-3.6-.5-5.1-1.4l-.4-.2-3.8 1 1-3.7-.2-.4A9.6 9.6 0 1 1 12.2 21.8Zm5.3-7.2c-.3-.1-1.7-.8-2-1-.3-.1-.5-.1-.7.2l-1 1.2c-.2.2-.4.2-.7.1a7.8 7.8 0 0 1-2.3-1.4 8.5 8.5 0 0 1-1.6-2c-.2-.3 0-.5.1-.6l.5-.6.3-.5c.1-.2 0-.4 0-.6l-.9-2c-.2-.6-.5-.5-.7-.5h-.6c-.2 0-.6.1-.9.4-.3.3-1.2 1.2-1.2 2.9s1.2 3.3 1.4 3.5c.2.2 2.5 3.8 6 5.3.8.4 1.5.6 2 .7.9.3 1.7.2 2.3.1.7-.1 1.7-.7 1.9-1.4.2-.7.2-1.3.2-1.4-.1-.1-.3-.2-.6-.4Z" /></svg>;
  }
}

export function socialIconLinkClass(platform: Platform) {
  return `group inline-flex size-10 items-center justify-center rounded-lg transition-[color,background-color,transform] duration-200 ease-out hover:-translate-y-0.5 hover:text-white focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 active:translate-y-0 ${platformStyles[platform]}`;
}
