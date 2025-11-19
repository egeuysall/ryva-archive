import { PortableTextBlock } from 'next-sanity';

export interface SanityImage {
  asset: {
    _id: string;
    url: string;
  };
  alt?: string;
}

export interface Author {
  name: string;
  slug?: {
    current: string;
  };
  image?: SanityImage;
  bio?: PortableTextBlock[];
}

export interface Category {
  _id: string;
  title: string;
  slug: {
    current: string;
  };
}

export interface Post {
  _id: string;
  title: string;
  slug: {
    current: string;
  };
  publishedAt: string;
  excerpt?: string;
  body?: PortableTextBlock[];
  mainImage?: SanityImage;
  author?: Author;
  categories?: Category[];
}
