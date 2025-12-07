# Icon Usage Guidelines

## Overview

Ryva uses three icon sources: **Lucide React** (primary), **React Icons** (brands), and **Custom Assets** (Ryva logos).

---

## 1. Lucide React

**Default for all UI icons.**

```tsx
import { User, Settings, Home } from 'lucide-react';

<Settings className="h-4 w-4" />;
```

**When to use:** UI components, feature icons, actions (edit, delete, save)
**Package:** `lucide-react`

---

## 2. React Icons

**Use only for brand/logo icons not in Lucide.**

```tsx
import { FaGoogle, FaGithub } from 'react-icons/fa';

<FaGoogle className="h-4 w-4" />;
```

**When to use:** OAuth providers, social media, third-party logos
**Package:** `react-icons`

---

## 3. Custom Icons

**Location:** `apps/web/public/icons/`

```tsx
import Image from 'next/image';

<Image src="/icons/ryva-logo.svg" alt="Ryva" width={24} height={24} />;
```

**When to use:** Ryva brand assets, custom illustrations, partner logos
**Naming:** Use kebab-case (`brand-logo.svg`)

---

## Resources

- **Lucide:** https://lucide.dev/icons
- **React Icons:** https://react-icons.github.io/react-icons
