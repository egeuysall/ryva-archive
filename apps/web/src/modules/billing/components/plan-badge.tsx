'use client';

import { Badge } from '@/components/ui/badge';
import { cn } from '@/lib/utils';

type Plan = 'free' | 'personal' | 'team' | 'enterprise';

interface PlanBadgeProps {
  plan: Plan;
  className?: string;
}

const planConfig: Record<Plan, { label: string; className: string }> = {
  free: {
    label: 'Free',
    className: 'bg-gray-100 text-gray-800 hover:bg-gray-100 dark:bg-gray-800 dark:text-gray-100',
  },
  personal: {
    label: 'Personal',
    className: 'bg-blue-100 text-blue-800 hover:bg-blue-100 dark:bg-blue-900 dark:text-blue-100',
  },
  team: {
    label: 'Team',
    className:
      'bg-purple-100 text-purple-800 hover:bg-purple-100 dark:bg-purple-900 dark:text-purple-100',
  },
  enterprise: {
    label: 'Enterprise',
    className:
      'bg-amber-100 text-amber-800 hover:bg-amber-100 dark:bg-amber-900 dark:text-amber-100',
  },
};

export function PlanBadge({ plan, className }: PlanBadgeProps) {
  const config = planConfig[plan];

  return (
    <Badge variant="secondary" className={cn(config.className, className)}>
      {config.label}
    </Badge>
  );
}
