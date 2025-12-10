'use client';

import React, { createContext, useContext, useState, useEffect, useMemo, useCallback } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { toast } from 'sonner';
import { useUser } from '@/modules/auth/hooks/use-auth-api';
import type { OrganizationMembership } from '@/lib/api/types';
import { isReservedSubdomain } from '@/lib/reserved-subdomains';

interface OrganizationContextValue {
  activeOrganization: OrganizationMembership | null;
  setActiveOrganization: (org: OrganizationMembership | null) => void;
  organizations: OrganizationMembership[];
  isLoading: boolean;
  subdomain: string | null;
}

const OrganizationContext = createContext<OrganizationContextValue | undefined>(undefined);

const ACTIVE_ORG_KEY = 'ryva:active-org-id';

/**
 * Extract subdomain from hostname
 * Returns null if the subdomain is reserved or if there's no valid subdomain
 * Examples:
 * - app.ryva.dev -> null (reserved)
 * - api.ryva.dev -> null (reserved)
 * - acme.ryva.dev -> acme
 * - localhost:3000 -> null
 * - acme.localhost:3000 -> acme (for local dev)
 */
function getSubdomain(): string | null {
  if (typeof window === 'undefined') return null;

  const hostname = window.location.hostname;

  // Development
  if (hostname === 'localhost' || hostname === '127.0.0.1') {
    return null;
  }

  // Check for subdomain.localhost pattern (local dev with wildcard)
  if (hostname.includes('.localhost')) {
    const parts = hostname.split('.');
    if (parts.length >= 2) {
      const subdomain = parts[0];
      // Skip reserved subdomains
      if (!isReservedSubdomain(subdomain)) {
        return subdomain;
      }
    }
    return null;
  }

  // Production - check for subdomain.ryva.dev or subdomain.yourdomain.com
  const parts = hostname.split('.');
  if (parts.length >= 3) {
    const subdomain = parts[0];
    // Skip reserved subdomains (these are for system use)
    if (!isReservedSubdomain(subdomain)) {
      return subdomain;
    }
  }

  return null;
}

export function OrganizationProvider({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { data: user, isLoading: isUserLoading } = useUser();
  const [activeOrganization, setActiveOrganizationState] = useState<OrganizationMembership | null>(
    null
  );
  const subdomain = useMemo(() => getSubdomain(), []);

  // Memoize organizations to prevent unnecessary re-renders
  const organizations = useMemo(() => user?.organizations || [], [user]);

  // Check for unauthorized subdomain error
  useEffect(() => {
    const error = searchParams.get('error');
    if (error === 'unauthorized_subdomain') {
      toast.error('Access Denied', {
        description: 'You do not have access to this organization.',
      });
      // Clear the error parameter
      const url = new URL(window.location.href);
      url.searchParams.delete('error');
      router.replace(url.pathname + url.search);
    }
  }, [searchParams, router]);

  // Initialize state based on subdomain and localStorage
  useEffect(() => {
    if (isUserLoading || !user) return;

    const initializeOrganization = () => {
      // If there's a subdomain, try to match it to an organization
      if (subdomain) {
        const matchedOrg = organizations.find(
          org => org.organization_slug?.toLowerCase() === subdomain.toLowerCase()
        );

        if (matchedOrg) {
          setActiveOrganizationState(matchedOrg);
          localStorage.setItem(ACTIVE_ORG_KEY, matchedOrg.organization_id);
          return;
        }
      }

      // No subdomain - check localStorage for last selected org
      const savedOrgId = localStorage.getItem(ACTIVE_ORG_KEY);

      if (savedOrgId) {
        const savedOrg = organizations.find(org => org.organization_id === savedOrgId);
        if (savedOrg) {
          setActiveOrganizationState(savedOrg);
          return;
        }
      }

      // No saved org or saved org doesn't exist - auto-select first organization
      if (organizations.length > 0) {
        setActiveOrganizationState(organizations[0]);
        localStorage.setItem(ACTIVE_ORG_KEY, organizations[0].organization_id);
      } else {
        setActiveOrganizationState(null);
        localStorage.removeItem(ACTIVE_ORG_KEY);
      }
    };

    initializeOrganization();
  }, [user, organizations, isUserLoading, subdomain]);

  const setActiveOrganization = useCallback((org: OrganizationMembership | null) => {
    if (org === null) {
      setActiveOrganizationState(null);
      localStorage.removeItem(ACTIVE_ORG_KEY);
    } else {
      setActiveOrganizationState(org);
      localStorage.setItem(ACTIVE_ORG_KEY, org.organization_id);
    }
  }, []);

  const value: OrganizationContextValue = {
    activeOrganization,
    setActiveOrganization,
    organizations,
    isLoading: isUserLoading,
    subdomain,
  };

  return <OrganizationContext.Provider value={value}>{children}</OrganizationContext.Provider>;
}

export function useOrganization() {
  const context = useContext(OrganizationContext);
  if (context === undefined) {
    throw new Error('useOrganization must be used within an OrganizationProvider');
  }
  return context;
}
