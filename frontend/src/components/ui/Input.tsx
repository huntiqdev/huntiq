'use client';

import { InputHTMLAttributes, forwardRef, useId } from 'react';
import { cn } from '@/lib/utils';
import { FieldWrapper } from './FieldWrapper';

export interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  hint?: string;
}

export const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, hint, className, id, required, ...props }, ref) => {
    const reactId = useId();
    const inputId = id || reactId;

    return (
      <FieldWrapper label={label} htmlFor={inputId} required={required} error={error}>
        <input
          ref={ref}
          id={inputId}
          required={required}
          aria-invalid={Boolean(error) || undefined}
          {...props}
          className={cn(
            'hq-input px-3.5 py-2.5 text-base sm:text-sm',
            error && 'border-[var(--color-danger)] focus:ring-[var(--color-danger)]',
            className,
          )}
        />
        {hint && !error && (
          <p className="text-[11px] text-[var(--color-text-muted)] mt-0.5">{hint}</p>
        )}
      </FieldWrapper>
    );
  },
);

Input.displayName = 'Input';
