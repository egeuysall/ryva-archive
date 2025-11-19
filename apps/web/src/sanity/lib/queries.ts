import { groq } from 'next-sanity';

// Query to get all published posts
export const postsQuery = groq`*[_type == "post" && defined(publishedAt)] | order(publishedAt desc) {
  _id,
  title,
  slug,
  publishedAt,
  "excerpt": array::join(string::split((pt::text(body)), "")[0..255], "") + "...",
  mainImage {
    asset->{
      _id,
      url
    },
    alt
  },
  author->{
    name,
    image {
      asset->{
        _id,
        url
      }
    }
  },
  categories[]->{
    _id,
    title,
    slug
  }
}`;

// Query to get paginated posts
export const paginatedPostsQuery = groq`{
  "posts": *[_type == "post" && defined(publishedAt)] | order(publishedAt desc) [$start...$end] {
    _id,
    title,
    slug,
    publishedAt,
    "excerpt": array::join(string::split((pt::text(body)), "")[0..255], "") + "...",
    mainImage {
      asset->{
        _id,
        url
      },
      alt
    },
    author->{
      name,
      image {
        asset->{
          _id,
          url
        }
      }
    },
    categories[]->{
      _id,
      title,
      slug
    }
  },
  "total": count(*[_type == "post" && defined(publishedAt)])
}`;

// Query to get a single post by slug
export const postBySlugQuery = groq`*[_type == "post" && slug.current == $slug][0] {
  _id,
  title,
  slug,
  publishedAt,
  body,
  mainImage {
    asset->{
      _id,
      url
    },
    alt
  },
  author->{
    name,
    slug,
    image {
      asset->{
        _id,
        url
      }
    },
    bio
  },
  categories[]->{
    _id,
    title,
    slug
  }
}`;

// Query to get recent posts for homepage
export const recentPostsQuery = groq`*[_type == "post" && defined(publishedAt)] | order(publishedAt desc)[0..2] {
  _id,
  title,
  slug,
  publishedAt,
  "excerpt": array::join(string::split((pt::text(body)), "")[0..150], "") + "...",
  mainImage {
    asset->{
      _id,
      url
    },
    alt
  },
  author->{
    name
  }
}`;
