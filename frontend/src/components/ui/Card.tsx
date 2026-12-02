import { ReactNode } from 'react';
import { cn } from '@/lib/utils';

interface Props {
  children: ReactNode;
  className?: string;
  padding?: boolean;
  variant?: 'default' | 'raised' | 'subtle' | 'dots';
}

export function Card({ children, className, padding = true, variant = 'default' }: Props) {
  const variantCls =
    variant === 'raised'
      ? 'hq-surface-raised'
      : variant === 'subtle'
        ? 'hq-surface-subtle'
        : variant === 'dots'
          ? 'hq-surface surface-dots-soft'
          : 'hq-surface';

  return (
    <div className={cn(variantCls, 'rounded-2xl', padding && 'p-5', className)}>
      {children}
    </div>
  );
}
