'use client';

import { ButtonHTMLAttributes, ReactNode } from 'react';
import { cn } from '@/lib/utils';
import { Loader2 } from 'lucide-react';

export type ButtonVariant =
  | 'primary'
  | 'secondary'
  | 'tertiary'
  | 'outline'
  | 'ghost'
  | 'destructive'
  | 'danger'
  | 'success'
  | 'premium'
  | 'icon-only';

export type ButtonSize = 'sm' | 'md' | 'lg';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  loading?: boolean;
  loadingText?: string;
  fullWidth?: boolean;
  children: ReactNode;
}

const variantStyles: Record<ButtonVariant, string> = {
  primary:
    'bg-gradient-to-b from-[#1E73EA] to-[#145DC8] hover:from-[#1769E0] hover:to-[#104EA9] active:from-[#104EA9] active:to-[#0C3C84] text-white border border-blue-400/30 shadow-sm shadow-blue-900/20 focus-visible:ring-2 focus-visible:ring-[var(--color-accent)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--color-background)]',
  secondary:
    'bg-[var(--color-surface-raised)] hover:bg-[var(--color-surface-subtle)] text-[var(--color-text-primary)] border border-[var(--color-border-strong)] shadow-xs focus-visible:ring-2 focus-visible:ring-[var(--color-accent)] focus-visible:ring-offset-1',
  tertiary:
    'bg-[var(--color-accent-soft)] text-[var(--color-accent)] dark:text-[#66BAFF] border border-blue-500/20 hover:border-blue-500/40 focus-visible:ring-2 focus-visible:ring-[var(--color-accent)]',
  outline:
    'bg-transparent border border-[var(--color-accent)] text-[var(--color-accent)] dark:text-[#66BAFF] hover:bg-[var(--color-accent-soft)] focus-visible:ring-2 focus-visible:ring-[var(--color-accent)]',
  ghost:
    'bg-transparent hover:bg-[var(--color-surface-subtle)] text-[var(--color-text-secondary)] hover:text-[var(--color-text-primary)] focus-visible:ring-2 focus-visible:ring-[var(--color-accent)]',
  destructive:
    'bg-gradient-to-b from-[#E14656] to-[#C23242] hover:from-[#DC3647] hover:to-[#A82735] text-white border border-red-400/25 shadow-xs focus-visible:ring-2 focus-visible:ring-[var(--color-danger)]',
  danger:
    'bg-gradient-to-b from-[#E14656] to-[#C23242] hover:from-[#DC3647] hover:to-[#A82735] text-white border border-red-400/25 shadow-xs focus-visible:ring-2 focus-visible:ring-[var(--color-danger)]',
  success:
    'bg-gradient-to-b from-[#17B273] to-[#128E5B] hover:from-[#16A36A] hover:to-[#0F764C] text-white border border-emerald-400/25 shadow-xs focus-visible:ring-2 focus-visible:ring-[var(--color-success)]',
  premium:
    'bg-gradient-to-r from-[#8B5CF6] to-[#5B5BE6] hover:from-[#7C3AED] hover:to-[#4F46E5] text-white border border-violet-300/25 shadow-xs focus-visible:ring-2 focus-visible:ring-[var(--color-premium)]',
  'icon-only':
    'min-h-[44px] min-w-[44px] p-2.5 rounded-xl bg-[var(--color-surface-raised)] border border-[var(--color-border)] text-[var(--color-text-secondary)] hover:text-[var(--color-accent)] hover:border-[var(--color-border-strong)] focus-visible:ring-2 focus-visible:ring-[var(--color-accent)]',
};

const sizeStyles: Record<ButtonSize, string> = {
  sm: 'px-3.5 py-2 text-xs rounded-xl min-h-[40px]',
  md: 'px-4 py-2.5 text-sm rounded-xl min-h-[44px]',
  lg: 'px-6 py-3.5 text-base rounded-2xl min-h-[48px]',
};

export function Button({
  variant = 'primary',
  size = 'md',
  loading = false,
  loadingText,
  fullWidth = false,
  className,
  children,
  disabled,
  onClick,
  ...props
}: ButtonProps) {
  const isDisabled = disabled || loading;

  return (
    <button
      {...props}
      disabled={isDisabled}
      aria-busy={loading}
      onClick={(e) => {
        if (isDisabled) {
          e.preventDefault();
          return;
        }
        if (onClick) onClick(e);
      }}
      className={cn(
        'font-bold tap-bounce select-none whitespace-normal text-center leading-tight',
        'inline-flex items-center justify-center gap-2 outline-none cursor-pointer',
        'disabled:opacity-50 disabled:cursor-not-allowed disabled:pointer-events-none',
        variantStyles[variant],
        variant !== 'icon-only' && sizeStyles[size],
        fullWidth && 'w-full',
        className,
      )}
    >
      {loading ? (
        <>
          <Loader2 className="w-4 h-4 animate-spin shrink-0" aria-hidden="true" />
          <span>{loadingText || children}</span>
        </>
      ) : (
        children
      )}
    </button>
  );
}
