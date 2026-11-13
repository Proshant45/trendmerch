---
name: TrendMerch
description: A culturally alert, trustworthy storefront for trend-driven merchandise, drops, and customization.
colors:
  brand-accent: "#1570D1"
  brand-accent-ink: "#1762B6"
  success: "#137D41"
  background: "#FFFFFF"
  foreground: "#202020"
  primary: "#303030"
  primary-foreground: "#FAFAFA"
  secondary: "#F7F7F7"
  muted-foreground: "#747474"
  border: "#E8E8E8"
  destructive: "#D90036"
typography:
  display:
    fontFamily: "Geist, Arial, sans-serif"
    fontWeight: 700
    lineHeight: 1.2
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "Geist, Arial, sans-serif"
    fontSize: "1rem"
    fontWeight: 500
    lineHeight: 1.4
  body:
    fontFamily: "Geist, Arial, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "Geist, Arial, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "0.02em"
rounded:
  sm: "6px"
  md: "8px"
  lg: "10px"
  xl: "14px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "16px"
  lg: "24px"
  xl: "32px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    rounded: "{rounded.md}"
    height: "32px"
    padding: "0 10px"
  button-outline:
    backgroundColor: "{colors.background}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.md}"
    height: "32px"
    padding: "0 10px"
  card-default:
    backgroundColor: "{colors.background}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.xl}"
    padding: "16px"
---

# Design System: TrendMerch

## 1. Overview

**Creative North Star: "The Trend-to-Merch Studio"**

TrendMerch is a social-commerce storefront that turns fast-moving cultural ideas into physical merchandise. It should feel like a focused creative studio joined to a dependable specialty counter: the concept creates desire, while the product type, relevant specifications, price, rights status, and fulfilment expectations make the order feel safe.

The visual language is premium through precision, not ornament. Clean white surfaces, near-black working ink, strong product imagery, and controlled tonal layers let merchandise and trust signals carry attention. Black establishes the commerce hierarchy; cobalt appears only when an operational distinction or next step benefits from it. Avoid loud cyberpunk styling, promotional clutter, a legacy-back-office feel, and generic marketplace decoration.

**Key Characteristics:**

- Concept and product imagery given room to establish cultural relevance, physical quality, and character.
- Clear routes to browse by merchandise type or by inspiration without mixing those taxonomies.
- Clear price, fulfilment, and delivery information before checkout.
- Tonal hierarchy with crisp one-pixel boundaries.
- Familiar controls, predictable interaction, and calm feedback.

## 2. Colors

Near-neutral white and charcoal form the working field; a single cobalt accent anchors attention and the next step, never decorating the surface. A reserved green survives only to signal confirmation.

### Primary

- **Working Ink** (`#303030`; canonical `oklch(0.205 0 0)`): Primary actions, high-emphasis labels, and active interface states.
- **Cobalt Signal** (`#1570D1`; canonical `oklch(0.55 0.17 255)`): The supporting brand accent. Solid fills take white text (≈4.9:1). Reserve it for operational selection, time-sensitive drop state, and small meaningful indicators; primary commerce controls may remain black.
- **Cobalt Ink** (`#1762B6`; canonical `oklch(0.5 0.15 255)`): Accent text, links, icons, and focus/ring treatment on light surfaces where the signal fill would not meet text contrast (≈6:1 on white).

### Neutral

- **Clean Surface** (`#FFFFFF`; canonical `oklch(1 0 0)`): Page, card, and popover surfaces.
- **Soft Layer** (`#F7F7F7`; canonical `oklch(0.97 0 0)`): Hover fills, secondary buttons, and low-emphasis grouped content.
- **Quiet Copy** (`#747474`; canonical `oklch(0.556 0 0)`): Supporting metadata only; never use it for essential instructions.
- **Fine Boundary** (`#E8E8E8`; canonical `oklch(0.922 0 0)`): Table rules, fields, and surface separation.

### Semantic

- **Verified Green** (`#137D41`; canonical `oklch(0.52 0.13 152)`): Confirmation and payment-verification states only — order success, "verified", the discount/savings line, success toasts. Not a general accent.
- **Correction Red** (`#D90036`; canonical `oklch(0.577 0.245 27.325)`): Errors and destructive actions only.

**The Earned Accent Rule.** Working Ink establishes hierarchy first. Cobalt Signal is supporting emphasis, not a default fill for every selected state, link, star, badge, or button. It must never become a background theme or decorative glow. Verified Green remains strictly semantic: done, paid, or verified.

## 3. Typography

**Display Font:** Geist, Arial, sans-serif

**Body Font:** Geist, Arial, sans-serif

**Label/Mono Font:** Geist Mono, ui-monospace, monospace for codes, identifiers, and tabular values that benefit from alignment.

**Character:** A single contemporary sans keeps commerce information modern and easy to scan. Weight and spacing create hierarchy instead of a second display face.

### Hierarchy

- **Display** (700, page-specific, 1.2): Concept, collection, product, and drop headings; use tight but readable tracking, never below `-0.04em`.
- **Headline** (500, 16px, 1.4): Product and content section titles.
- **Body** (400, 14px, 1.5): Product details, fulfilment guidance, and checkout content.
- **Label** (600–900, 10–12px, 1.25): Price metadata, fulfilment labels, table headings, and nav group labels.

**The Trust-First Rule.** Use type weight and tonal contrast to clarify the product, price, fulfilment type, and next step before adding color. Keep prose to 65–75ch; admin data tables may remain denser when the task requires it.

## 4. Elevation

The system is flat by default. Depth comes from white-versus-soft-layer contrast, borders, and panels—not large decorative shadows. Cards use a subtle foreground ring; overlays and menus rely on placement and bounded surfaces rather than soft floating effects.

**The Flat-By-Default Rule.** Do not combine a visible border with a wide soft shadow. Surface elevation must explain a relationship or an interaction state.

## 5. Components

### Buttons

- **Shape:** Compact rounded rectangles, normally 6–8px corners; icon-only controls match their height and use the same vocabulary.
- **Primary:** Working Ink background with near-white text; default height 32px with 10px horizontal padding.
- **Hover / Focus:** Primary darkens through opacity; focus uses the ring token. Active buttons shift down one pixel as tactile feedback.
- **Secondary / Ghost:** Soft Layer or transparent background; use for adjacent or lower-commitment actions.
- **Destructive:** Correction Red as text on a pale red fill, not a full red button unless the action is irreversible and explicit.

### Cards / Containers

- **Corner Style:** 10px outer corners, with 14px only where a larger card surface earns it.
- **Background:** Clean Surface, with a `1px` low-contrast ring rather than a decorative drop shadow.
- **Internal Padding:** 16px by default; 12px for compact cards. Never nest cards solely to create spacing.

### Product Presentation

- **Imagery:** Product photos, artwork, and merchandise mockups are primary evidence of relevance and quality, not decoration. A shopper must be able to distinguish the physical product at a glance. Use clear, large images with accurate alt text.
- **Purchase Clarity:** Keep merchandise type, price, selected options, ready-stock versus preorder state, preorder close date, and estimated fulfilment window close to the purchase action.
- **Conditional Specifications:** Show only attributes relevant to the merchandise type. A hoodie may show fabric and GSM; a cap may show material and closure; a bag may show dimensions and capacity.
- **Concept Continuity:** When one concept appears on several merchandise types, link those applications as a collection without treating them as variants of the same physical product.
- **Trust Signals:** Explain manual payment verification and delivery expectations in plain language, rather than hiding important constraints behind tooltips or checkout steps.

### Inputs / Fields

- **Style:** Clean Surface with Fine Boundary and 6–8px corners.
- **Focus:** A visible cobalt or neutral high-contrast border/ring treatment, chosen for the surrounding surface; preserve keyboard focus at all times.
- **Error / Disabled:** Correction Red communicates invalid state; disabled controls lower opacity and disable pointer input without losing legibility.

### Navigation

- **Style:** A calm white sidebar or header with concise labels and predictable grouping.
- **States:** Inactive items use Quiet Copy; hover receives a Soft Layer fill; the current page uses Working Ink or a clearly bounded neutral active state. Do not introduce an unrelated navigation accent.
- **Mobile:** The same navigation moves into a sheet rather than compressing labels beyond readability.

### Storefront Authentication

- **Continuity:** Sign-in, registration, verification, and recovery remain inside the shared storefront header and footer. Center one bounded Clean Surface form panel on a Soft Layer field; do not introduce a separate auth brand world or decorative split-screen shell.
- **Form Treatment:** Reuse the standard Inputs / Fields, primary button, inline link, focus, disabled, and correction states rather than creating auth-only control styling.

### Status Badges

- **Style:** Small, legible semantic labels with restrained background tint and clear text; badges supplement status language, not replace it with color alone.

## 6. Do's and Don'ts

### Do:

- **Do** use Working Ink (`#303030`) for primary actions and essential high-emphasis content.
- **Do** let black-and-white hierarchy do most of the work and reserve Cobalt Signal (`#1570D1`) for earned operational emphasis.
- **Do** preserve 6–10px control rounding and 10–14px card rounding.
- **Do** make merchandise type, price, fulfilment type, preorder timing, payment expectations, and delivery information easy to scan before checkout.
- **Do** let people browse product categories and fast-changing cultural inspiration as separate axes.
- **Do** let product imagery do the primary persuasive work on storefront pages.
- **Do** respect reduced-motion preferences; keep state transitions short and non-blocking.

### Don't:

- **Don't** create loud cyberpunk styling: no decorative neon grids, glows, scan lines, or saturation-heavy dark surfaces.
- **Don't** recreate a cluttered legacy back office with dense unlabeled controls, arbitrary type scales, or inconsistent component states.
- **Don't** make the system feel like a generic marketplace through decorative promotion cards, excessive badges, unnecessary micro-copy, or interchangeable ecommerce UI.
- **Don't** make every product inherit apparel language, a size guide, fabric specifications, or size/color controls.
- **Don't** use movie, anime, television, celebrity, sports, or meme references as proof that a concept is legally safe to publish.
- **Don't** bury ready-stock versus preorder differences, payment verification, or delivery expectations after the customer commits to ordering.
- **Don't** use colored side-stripes wider than 1px, gradient text, or glassmorphism as decoration.
- **Don't** pair card borders with soft shadows wider than 8px, or use card radii above 16px.
