import { useMutation } from '@tanstack/react-query';
import type { JoinWaitlistRequest, JoinWaitlistResponse, WaitlistData } from '../types';
import { useWaitlistStore } from '@/stores/waitlist';

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

async function joinWaitlist(data: JoinWaitlistRequest): Promise<WaitlistData> {
  const response = await fetch(`${API_URL}/v1/waitlist`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  });

  const json: JoinWaitlistResponse = await response.json();

  if (!response.ok) {
    const errorMessage = json.error?.message || 'Failed to join waitlist';
    throw new Error(errorMessage);
  }

  if (!json.success || !json.data) {
    throw new Error('Invalid response from server');
  }

  return json.data;
}

export function useJoinWaitlist() {
  const setJoined = useWaitlistStore(state => state.setJoined);

  return useMutation({
    mutationFn: (data: JoinWaitlistRequest) => joinWaitlist(data),
    onSuccess: (data, variables) => {
      // Persist to local storage via Zustand
      if (data.position) {
        setJoined(variables.email, data.position);
      }
    },
  });
}
