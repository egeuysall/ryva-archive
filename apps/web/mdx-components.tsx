import type { MDXComponents } from 'mdx/types';
import Link from 'next/link';
import { CodeBlock } from '@/components/ui/code-block';

export function getMDXComponents(components: MDXComponents): MDXComponents {
  return {
    ...components,
    a: ({ href, children }) => <Link href={href as string}>{children}</Link>,
    pre: ({ children }) => {
      // MDX passes: <pre><code className="language-x">content</code></pre>
      // We want to extract content and pass to CodeBlock without the code wrapper
      if (typeof children === 'object' && children && 'props' in children) {
        const codeProps = children.props;
        const language = codeProps.className?.replace('language-', '') || 'typescript';
        const codeContent = codeProps.children;

        // Return CodeBlock directly - it handles its own rendering
        return <CodeBlock language={language}>{String(codeContent).trim()}</CodeBlock>;
      }

      return <pre>{children}</pre>;
    },
    code: ({ children, className }) => {
      // If it has language class, it's being processed by pre, just return children
      if (className?.startsWith('language-')) {
        return <>{children}</>;
      }
      // Inline code - use default rendering
      return <code>{children}</code>;
    },
  };
}

export function useMDXComponents(components: MDXComponents): MDXComponents {
  return getMDXComponents(components);
}
