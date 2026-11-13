"use client";

import React, { useState, useEffect } from "react";
import { DROP_01_CLOSES_AT } from "@/lib/mock-data";

export default function CountdownTimer({ target = DROP_01_CLOSES_AT, inverse = false, onOpenChange }: { target?: string; inverse?: boolean; onOpenChange?: (open: boolean) => void }) {
  const [mounted, setMounted] = useState(false);
  const [timeLeft, setTimeLeft] = useState({
    days: 0,
    hours: 0,
    minutes: 0,
    seconds: 0,
  });

  useEffect(() => {
    const mountTimer = window.setTimeout(() => {
      setMounted(true);
    }, 0);

    const targetDate = new Date(target);

    const calculateTimeLeft = () => {
      const difference = +targetDate - +new Date();
      onOpenChange?.(difference > 0);
      let newTimeLeft = { days: 0, hours: 0, minutes: 0, seconds: 0 };

      if (difference > 0) {
        newTimeLeft = {
          days: Math.floor(difference / (1000 * 60 * 60 * 24)),
          hours: Math.floor((difference / (1000 * 60 * 60)) % 24),
          minutes: Math.floor((difference / 1000 / 60) % 60),
          seconds: Math.floor((difference / 1000) % 60),
        };
      }
      setTimeLeft(newTimeLeft);
    };

    calculateTimeLeft();
    const timer = setInterval(calculateTimeLeft, 1000);

    return () => {
      window.clearTimeout(mountTimer);
      clearInterval(timer);
    };
  }, [onOpenChange, target]);

  if (!mounted) {
    return (
      <div className="flex space-x-2 text-muted-foreground font-mono animate-pulse">
        <span>03D</span> : <span>23H</span> : <span>59M</span> : <span>59S</span>
      </div>
    );
  }

  const formatNumber = (num: number) => String(num).padStart(2, "0");
  const hasEnded = Object.values(timeLeft).every((value) => value === 0);
  const supportingText = inverse ? "text-primary-foreground/65" : "text-muted-foreground";

  if (hasEnded) {
    return (
      <div role="status" className="inline-flex min-h-11 items-center rounded-lg bg-card px-4 text-sm font-semibold text-foreground">
        Preorder window closed
      </div>
    );
  }

  return (
    <div role="timer" aria-label={`${timeLeft.days} days, ${timeLeft.hours} hours, ${timeLeft.minutes} minutes, and ${timeLeft.seconds} seconds remaining`} className="flex gap-2 sm:gap-3">
      {/* Days */}
      <div className="flex flex-col items-center">
        <div className="flex size-14 items-center justify-center rounded-lg border border-border bg-card font-mono text-xl font-bold tabular-nums text-foreground sm:size-16 sm:text-2xl">
          {formatNumber(timeLeft.days)}
        </div>
        <span className={`mt-1 text-xs font-medium ${supportingText}`}>
          Days
        </span>
      </div>

      <div className={`flex h-14 items-center justify-center pb-1 font-mono text-xl font-bold sm:h-16 sm:pb-1.5 sm:text-2xl ${supportingText}`}>:</div>

      {/* Hours */}
      <div className="flex flex-col items-center">
        <div className="flex size-14 items-center justify-center rounded-lg border border-border bg-card font-mono text-xl font-bold tabular-nums text-foreground sm:size-16 sm:text-2xl">
          {formatNumber(timeLeft.hours)}
        </div>
        <span className={`mt-1 text-xs font-medium ${supportingText}`}>
          Hrs
        </span>
      </div>

      <div className={`flex h-14 items-center justify-center pb-1 font-mono text-xl font-bold sm:h-16 sm:pb-1.5 sm:text-2xl ${supportingText}`}>:</div>

      {/* Minutes */}
      <div className="flex flex-col items-center">
        <div className="flex size-14 items-center justify-center rounded-lg border border-border bg-card font-mono text-xl font-bold tabular-nums text-foreground sm:size-16 sm:text-2xl">
          {formatNumber(timeLeft.minutes)}
        </div>
        <span className={`mt-1 text-xs font-medium ${supportingText}`}>
          Min
        </span>
      </div>

      <div className={`flex h-14 items-center justify-center pb-1 font-mono text-xl font-bold sm:h-16 sm:pb-1.5 sm:text-2xl ${supportingText}`}>:</div>

      {/* Seconds */}
      <div className="flex flex-col items-center">
        <div className="flex size-14 items-center justify-center rounded-lg border border-brand-accent-ink/30 bg-card font-mono text-xl font-bold tabular-nums text-brand-accent-ink sm:size-16 sm:text-2xl">
          {formatNumber(timeLeft.seconds)}
        </div>
        <span className="mt-1 text-xs font-medium text-brand-accent-ink">
          Sec
        </span>
      </div>
    </div>
  );
}
