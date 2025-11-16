import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { WaitlistSuccess } from '@/modules/waitlist/components/waitlist-success';

describe('WaitlistSuccess Component', () => {
  const mockReset = vi.fn();

  beforeEach(() => {
    mockReset.mockClear();
  });

  const defaultProps = {
    email: 'test@example.com',
    hasJoined: true,
    onReset: mockReset,
  };

  describe('Rendering', () => {
    it('should render success title', () => {
      render(<WaitlistSuccess {...defaultProps} />);

      expect(screen.getByText("You're on the list!")).toBeInTheDocument();
    });

    it('should display email address', () => {
      render(<WaitlistSuccess {...defaultProps} />);

      expect(screen.getByText(/test@example.com/i)).toBeInTheDocument();
    });

    it('should display notification message', () => {
      render(<WaitlistSuccess {...defaultProps} />);

      expect(screen.getByText(/we'll notify/i)).toBeInTheDocument();
      expect(screen.getByText(/test@example.com/i)).toBeInTheDocument();
    });
  });

  describe('Position Display', () => {
    it('should show position when provided', () => {
      render(<WaitlistSuccess {...defaultProps} position={42} />);

      expect(screen.getByText(/#42/i)).toBeInTheDocument();
      expect(screen.getByText(/in line/i)).toBeInTheDocument();
    });

    it('should not show position when null', () => {
      render(<WaitlistSuccess {...defaultProps} position={null} />);

      expect(screen.queryByText(/#/)).not.toBeInTheDocument();
    });

    it('should show position 1', () => {
      render(<WaitlistSuccess {...defaultProps} position={1} />);

      expect(screen.getByText(/#1/i)).toBeInTheDocument();
    });
  });

  describe('Reset Button', () => {
    it('should show reset button when hasJoined is true', () => {
      render(<WaitlistSuccess {...defaultProps} hasJoined={true} />);

      expect(
        screen.getByRole('button', { name: /join with a different email/i })
      ).toBeInTheDocument();
    });

    it('should not show reset button when hasJoined is false', () => {
      render(<WaitlistSuccess {...defaultProps} hasJoined={false} />);

      expect(
        screen.queryByRole('button', { name: /join with a different email/i })
      ).not.toBeInTheDocument();
    });

    it('should call onReset when button clicked', async () => {
      const user = userEvent.setup();
      render(<WaitlistSuccess {...defaultProps} hasJoined={true} />);

      await user.click(screen.getByRole('button', { name: /join with a different email/i }));

      expect(mockReset).toHaveBeenCalledTimes(1);
    });

    it('should have outline variant', () => {
      render(<WaitlistSuccess {...defaultProps} hasJoined={true} />);

      const button = screen.getByRole('button', { name: /join with a different email/i });
      // Button should not have the primary background classes
      expect(button).not.toHaveClass('bg-primary');
    });
  });

  describe('Notification Message', () => {
    it('should show correct notification text', () => {
      render(<WaitlistSuccess {...defaultProps} />);

      expect(screen.getByText(/we'll notify/i)).toBeInTheDocument();
      expect(screen.getByText(/when we're ready/i)).toBeInTheDocument();
    });
  });
});
