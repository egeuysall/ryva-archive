interface MDXFrontmatter {
  title?: string;
  description?: string;
  keywords?: string[];
  author?: string;
  publishedAt?: string;
}

interface ParsedMDX {
  frontmatter: MDXFrontmatter;
  content: string;
}

/**
 * Parse MDX content and extract frontmatter
 */
export function parseMDXFrontmatter(content: string): ParsedMDX {
  const frontmatterRegex = /^---\n([\s\S]*?)\n---\n([\s\S]*)$/;
  const match = content.match(frontmatterRegex);

  if (!match) {
    return {
      frontmatter: {},
      content,
    };
  }

  const [, frontmatterStr, mdxContent] = match;
  const frontmatter: MDXFrontmatter = {};

  // Parse YAML-like frontmatter
  const lines = frontmatterStr.split('\n');
  for (const line of lines) {
    const [key, ...valueParts] = line.split(':');
    if (!key || valueParts.length === 0) continue;

    const value = valueParts.join(':').trim();
    const trimmedKey = key.trim();

    if (trimmedKey === 'keywords') {
      // Parse array: ["key1", "key2"]
      const arrayMatch = value.match(/\[(.*?)\]/);
      if (arrayMatch) {
        frontmatter.keywords = arrayMatch[1]
          .split(',')
          .map(k => k.trim().replace(/['"]/g, ''))
          .filter(Boolean);
      }
    } else if (
      trimmedKey === 'title' ||
      trimmedKey === 'description' ||
      trimmedKey === 'author' ||
      trimmedKey === 'publishedAt'
    ) {
      frontmatter[trimmedKey] = value.replace(/^["']|["']$/g, '');
    }
  }

  return {
    frontmatter,
    content: mdxContent,
  };
}

/**
 * Extract description from MDX content (first paragraph)
 */
export function extractDescriptionFromContent(content: string, maxLength = 160): string {
  // Remove frontmatter
  const contentWithoutFrontmatter = content.replace(/^---\n[\s\S]*?\n---\n/, '');

  // Remove markdown syntax
  const plainText = contentWithoutFrontmatter
    .replace(/^#{1,6}\s+/gm, '') // Remove headers
    .replace(/\[([^\]]+)\]\([^)]+\)/g, '$1') // Remove links
    .replace(/`{1,3}[^`]+`{1,3}/g, '') // Remove code
    .replace(/[*_~]/g, '') // Remove emphasis
    .trim();

  // Get first paragraph
  const firstParagraph = plainText.split('\n\n')[0] || plainText.split('\n')[0] || '';

  if (firstParagraph.length <= maxLength) {
    return firstParagraph;
  }

  // Truncate at word boundary
  const truncated = firstParagraph.slice(0, maxLength);
  const lastSpace = truncated.lastIndexOf(' ');
  return truncated.slice(0, lastSpace) + '...';
}
