import * as Sentry from '@sentry/nextjs';

Sentry.init({
  dsn: 'https://6ed8c2eadd2f1e8d79d3fcc3651a99e3@o4509741491355648.ingest.us.sentry.io/4510318488059904',

  environment: process.env.NODE_ENV || 'development',

  tracesSampleRate: 1.0,

  debug: false,

  replaysOnErrorSampleRate: 1.0,

  replaysSessionSampleRate: 0.1,

  integrations: [
    Sentry.replayIntegration({
      maskAllText: true,
      blockAllMedia: true,
    }),
  ],
});
