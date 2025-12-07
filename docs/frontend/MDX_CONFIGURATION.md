# MDX Configuration for Legal Pages

## Overview

Converted Privacy Policy and Terms of Service pages from React components to MDX format for easier content management and better developer experience. Uses existing Tailwind Typography styles from `globals.css`.

## What Changed

### 1. Next.js Configuration

**File:** `apps/web/next.config.ts`

Merged MDX support into the existing Next.js config with Sentry:

- Added `@next/mdx` integration
- Configured `pageExtensions` to include `.mdx` files
- Wrapped config with both `withMDX` and `withSentryConfig`

```typescript
// Configure pageExtensions to include MDX files
pageExtensions: ['js', 'jsx', 'md', 'mdx', 'ts', 'tsx'],

// Configure MDX
const withMDX = createMDX({
  options: {
    remarkPlugins: [],
    rehypePlugins: [],
  },
});

// Merge MDX config with Next.js config, then wrap with Sentry
export default withSentryConfig(withMDX(nextConfig), { ... });
```

### 2. MDX Components Configuration

**File:** `apps/web/mdx-components.tsx` (root, required by Next.js)

Minimal configuration that only overrides links to use Next.js `Link` component:

```tsx
import type { MDXComponents } from 'mdx/types';
import Link from 'next/link';

export function useMDXComponents(components: MDXComponents): MDXComponents {
  return {
    a: ({ href, children }) => <Link href={href as string}>{children}</Link>,
    ...components,
  };
}
```

**Why so simple?**
All typography styles are already defined in `apps/web/src/styles/globals.css` using Tailwind Typography plugin:

- Headings (h1-h4) with proper spacing and font weights
- Paragraphs, lists, blockquotes, code blocks
- Tables, links, strong, em
- Dark mode support built-in
- Prose classes for content areas

### 3. MDX Layout Component

**File:** `apps/web/src/components/mdx-layout.tsx`

Shared layout for legal pages:

```tsx
export default function MDXLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="container mx-auto max-w-4xl px-4 py-16">
      <div className="mb-8">
        <Button asChild variant="ghost" size="sm">
          <Link href="/">
            <ArrowLeft className="h-4 w-4" />
            Back to home
          </Link>
        </Button>
      </div>
      <article className="prose prose-gray dark:prose-invert max-w-none">{children}</article>
    </div>
  );
}
```

The `prose` class automatically applies all typography styles from `globals.css`.

### 4. Converted Pages

#### Privacy Policy

**Deleted:** `apps/web/src/app/(marketing)/privacy/page.tsx`
**Created:**

- `apps/web/src/app/(marketing)/privacy/layout.tsx` - Metadata and layout wrapper
- `apps/web/src/app/(marketing)/privacy/page.mdx` - Content in MDX format

#### Terms of Service

**Deleted:** `apps/web/src/app/(marketing)/terms/page.tsx`
**Created:**

- `apps/web/src/app/(marketing)/terms/layout.tsx` - Metadata and layout wrapper
- `apps/web/src/app/(marketing)/terms/page.mdx` - Content in MDX format

## Benefits

### 1. **Easier Content Management**

- Legal content is now in clean, readable Markdown
- No JSX boilerplate or manual HTML structure
- Non-technical team members can edit content easily

### 2. **Leverages Existing Styles**

- Uses Tailwind Typography plugin already configured
- All styles from `globals.css` apply automatically
- Consistent with the rest of the app
- Dark mode works out of the box

### 3. **Better Developer Experience**

- Content separated from presentation
- Minimal configuration needed
- Type-safe with TypeScript
- Next.js `Link` component for internal navigation

### 4. **SEO & Performance**

- Still server-rendered (no client-side hydration needed)
- Proper semantic HTML from Markdown
- Fast page loads

## File Structure

```
apps/web/
├── mdx-components.tsx                     # Root MDX config (just Link override)
├── next.config.ts                         # Next.js + MDX + Sentry config
└── src/
    ├── components/
    │   └── mdx-layout.tsx                # Shared layout for MDX pages
    ├── styles/
    │   └── globals.css                   # Typography styles (already exists)
    └── app/
        └── (marketing)/
            ├── privacy/
            │   ├── layout.tsx            # Privacy page metadata
            │   └── page.mdx              # Privacy policy content
            └── terms/
                ├── layout.tsx            # Terms page metadata
                └── page.mdx              # Terms of Service content
```

## Usage

### Editing Existing Pages

Simply edit the `.mdx` files:

```bash
apps/web/src/app/(marketing)/privacy/page.mdx
apps/web/src/app/(marketing)/terms/page.mdx
```

### Adding New Legal Pages

1. Create a new folder: `apps/web/src/app/(marketing)/new-page/`
2. Add `layout.tsx` for metadata:

```tsx
import MDXLayout from '@/components/mdx-layout';
import { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Page Title',
  description: 'Page description',
};

export default function Layout({ children }: { children: React.ReactNode }) {
  return <MDXLayout>{children}</MDXLayout>;
}
```

3. Add `page.mdx` with content:

```mdx
# Page Title

Your content here...
```

### Styling

All MDX content automatically gets styled via the `prose` class in `mdx-layout.tsx`, which applies styles from `globals.css`:

**Available automatically:**

- Headings with proper hierarchy and spacing
- Paragraph spacing and line height
- Lists (ul, ol) with proper indentation
- Links with primary color and hover states
- Code blocks and inline code
- Blockquotes with left border
- Tables with borders and alternating rows
- Strong and emphasis text
- Dark mode variants

### Using JSX in MDX

You can use React components directly in MDX:

```mdx
import { Alert } from '@/components/ui/alert';

# My Page

<Alert variant="warning">This is an important notice!</Alert>

Regular markdown content...
```

## MDX Features Available

### Basic Markdown

- **Bold**, _italic_
- Links: `[text](url)` (automatically uses Next.js `Link`)
- Lists (ordered and unordered)
- Code blocks with syntax highlighting
- Blockquotes
- Tables
- Horizontal rules

### JSX in Markdown

```mdx
<div className="custom-class">Custom JSX content</div>
```

### Import Components

```mdx
import { CustomComponent } from '@/components/custom';

# My Page

<CustomComponent prop="value" />
```

## Globals.css Typography Styles

The `globals.css` file already includes comprehensive typography styles:

```css
@layer base {
  h1 {
    @apply scroll-m-20 text-4xl font-extrabold tracking-tight;
  }

  h2 {
    @apply mt-10 scroll-m-20 pb-2 text-3xl font-semibold tracking-tight;
  }

  h3 {
    @apply mt-8 scroll-m-20 text-2xl font-semibold tracking-tight;
  }

  p {
    @apply leading-7 [&:not(:first-child)]:mt-6;
  }

  blockquote {
    @apply mt-6 border-l-2 pl-6 italic;
  }

  ul {
    @apply my-6 ml-6 list-disc [&>li]:mt-2;
  }

  a {
    @apply text-primary font-medium underline underline-offset-4;
  }

  code {
    @apply bg-muted relative rounded px-[0.3rem] py-[0.2rem] font-mono text-sm;
  }

  /* And many more prose styles... */
}
```

All these styles automatically apply to MDX content via the `prose` class.

## Dependencies

The following packages are required (already installed via pnpm):

- `@next/mdx` - MDX integration for Next.js
- `@mdx-js/loader` - Webpack loader for MDX
- `@mdx-js/react` - React runtime for MDX
- `@types/mdx` - TypeScript types for MDX

## Future Enhancements

Potential additions to consider:

1. **Remark/Rehype plugins** for enhanced Markdown features
2. **Syntax highlighting** for code blocks (e.g., `rehype-prism`)
3. **Table of contents** generation
4. **Reading time** estimation
5. **GitHub Flavored Markdown** (GFM) support
6. **Footnotes** support
7. **Math equations** (KaTeX/MathJax)

Example adding GFM:

```typescript
import remarkGfm from 'remark-gfm';

const withMDX = createMDX({
  options: {
    remarkPlugins: [remarkGfm],
    rehypePlugins: [],
  },
});
```

## Testing

- ✅ Linting passes
- ✅ TypeScript compilation (except pre-existing admin error)
- ✅ Pages render correctly at `/privacy` and `/terms`
- ✅ Back button navigation works
- ✅ Links between pages use Next.js `Link` component
- ✅ Dark mode styling applies correctly via `prose-invert`
- ✅ All typography from `globals.css` applies

## Related Documentation

- [Next.js MDX Documentation](https://nextjs.org/docs/app/building-your-application/configuring/mdx)
- [MDX Documentation](https://mdxjs.com/)
- [Tailwind Typography Plugin](https://tailwindcss.com/docs/typography-plugin)
- [Remark Plugins](https://github.com/remarkjs/remark/blob/main/doc/plugins.md)
- [Rehype Plugins](https://github.com/rehypejs/rehype/blob/main/doc/plugins.md)
