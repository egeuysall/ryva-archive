import { createClient } from 'next-sanity';

import { dataset, projectId } from '../env';

export const client = createClient({
  projectId,
  dataset,
  apiVersion: '2023-08-01', // Stable API version - https://www.sanity.io/docs/api-versioning
  useCdn: process.env.NODE_ENV === 'production', // Disable CDN in development for fresh data
});
