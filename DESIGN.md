---
name: "witchup"
description: "A soft futuristic collaboration workspace with porcelain cards over personal photographic places."
colors:
  primary: "#5b62d8"
  primary-hover: "#494fc0"
  selected-bg: "#eaeaff"
  selected-ink: "#4149ab"
  link-blue: "#0c66e4"
  neutral-bg: "#f7f8fa"
  porcelain: "#fefeff"
  white: "#fff"
  chrome: "rgb(250 251 255 / .9)"
  toolbar: "rgb(250 251 255 / .92)"
  board-header: "rgb(250 251 255 / .94)"
  list: "rgb(241 243 249 / .86)"
  ink: "#172b4d"
  muted: "#626f86"
  secondary-ink: "#44546f"
  line: "#dcdfe4"
  focus: "#7d82e5"
  warning-ink: "#8c4a12"
  warning-bg: "#fff4e5"
  success-ink: "#216e4e"
  error-ink: "#ae2e24"
typography:
  headline:
    fontFamily: '"SF Mono", "SFMono-Regular", "DM Mono", Menlo, Consolas, "Microsoft YaHei", monospace'
    fontSize: "25px"
    fontWeight: 650
    lineHeight: 1.35
    letterSpacing: "-.02em"
  board-title:
    fontFamily: '"SF Mono", "SFMono-Regular", "DM Mono", Menlo, Consolas, "Microsoft YaHei", monospace'
    fontSize: "23px"
    fontWeight: 650
    lineHeight: 1.35
  title:
    fontFamily: '"SF Mono", "SFMono-Regular", "DM Mono", Menlo, Consolas, "Microsoft YaHei", monospace'
    fontSize: "15px"
    fontWeight: 600
    lineHeight: 1.55
  body:
    fontFamily: '"SF Mono", "SFMono-Regular", "DM Mono", Menlo, Consolas, "Microsoft YaHei", monospace'
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.6
  label:
    fontFamily: '"SF Mono", "SFMono-Regular", "DM Mono", Menlo, Consolas, "Microsoft YaHei", monospace'
    fontSize: "13px"
    fontWeight: 500
  metadata:
    fontFamily: '"SF Mono", "SFMono-Regular", "DM Mono", Menlo, Consolas, "Microsoft YaHei", monospace'
    fontSize: "12px"
    fontWeight: 400
  code:
    fontFamily: '"SF Mono", "SFMono-Regular", "DM Mono", Menlo, Consolas, "Microsoft YaHei", monospace'
    fontSize: "13px"
    lineHeight: 1.95
rounded:
  control: "6px"
  preview: "8px"
  toolbar: "9px"
  card: "12px"
  dialog: "14px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
  xxl: "32px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.white}"
    rounded: "{rounded.control}"
    padding: "8px 13px"
  button-primary-hover:
    backgroundColor: "{colors.primary-hover}"
    textColor: "{colors.white}"
  button-secondary:
    backgroundColor: "#f1f2f4"
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
    padding: "8px 13px"
  task-card:
    backgroundColor: "{colors.porcelain}"
    textColor: "{colors.ink}"
    rounded: "{rounded.card}"
    padding: "14px"
  selected-filter:
    backgroundColor: "{colors.selected-bg}"
    textColor: "{colors.selected-ink}"
  board-list:
    backgroundColor: "{colors.list}"
    rounded: "{rounded.card}"
    padding: "12px"
---

# Design System: witchup

## Overview

**Creative North Star: "Porcelain over a personal place"**

Soft futurism makes a familiar project dashboard feel calm and tactile. Real photographic places fill the exposed board canvas; near-opaque porcelain cards hold the work. Blue, periwinkle and violet identify actions and selections without competing with task content.

This is an operating workspace for one owner guiding external AI sessions. Readability and clear distinctions between task progress, ownership, runtime and attention take precedence over atmosphere. Chinese and English interface labels share the same compact hierarchy; user-authored material keeps its original language.

**Key Characteristics:**
- Porcelain task cards with soft contact shadows.
- Graded translucency and blur across navigation, chrome and lists.
- Personal photography with adjustable shade and visible attribution.
- Compact monospaced typography and restrained periwinkle actions.

Scope: extracted from the effective cascade in [archived prototype styles](https://github.com/zxy920319/Witchup-Hub/tree/witchup-legacy-final/prototypes/collaboration-hifi/styles.css), its HTML and JavaScript. This refresh replaces the obsolete dark/lime direction. Product truth remains in `PRODUCT.md`; surface strategy remains in `.impeccable/surfaces/prototypes-collaboration-hifi-index-html.md`.

## Colors

### Primary

Periwinkle supplies the brand mark, primary actions, focus and selected controls. The deeper primary variant supplies hover feedback. Lavender selection surfaces pair with violet ink for navigation and attention filters.

### Secondary

Clear blue remains on links, information tags, session avatars and progress bars. It supports the established utility vocabulary rather than becoming a second dominant theme.

### Neutral

Porcelain cards and white project surfaces sit above cool gray lists. Navy carries primary text; muted slate carries descriptions, sources and runtime metadata. Photo chrome and lists use the exact alpha colors in the frontmatter; do not substitute uniform glass opacity throughout.

Semantic amber expresses waiting or interrupted conditions; green remains a small success/runtime indicator. Errors use restrained red. Every state includes text or a recognizable control state, never color alone. A selectable green solid background is a user option, not the default visual identity.

**The Stable Work Rule.** Change the photograph and its shade without recoloring task content or weakening the porcelain surface.

## Typography

Monospaced typography is the effective interface system across body text, headings, navigation, controls and code. Prefer locally installed SF Mono or SFMono-Regular; the prototype neither downloads nor bundles Apple fonts. Bundled DM Mono provides the primary Windows fallback, followed by Menlo, Consolas and the generic monospace fallback. Chinese characters fall back to Microsoft YaHei or an available CJK font. Instrument Sans assets remain linked, but the final font variables and body rule establish the monospaced stack as the source of truth. Task IDs inherit the same interface stack.

The frontmatter records the implemented hierarchy: page headline, board title, card title, body, labels and small metadata. Board titles reduce to (21px) on narrow screens. List headings use (14px, 650); project names use (17px, 650). Card summaries use (13px, 1.65) and clamp to two lines; full task details remain available on opening. Explanatory page copy stays within (65ch), reading content within (75ch). Avoid promotional display type and inflated headline scales.

## Layout

Desktop uses a fixed-width navigation rail (232px) and compact top bar (56px). The rail stays sticky at viewport height. Main content uses (28px 28px 32px) padding; the project grid has three columns, a (22px) gap and a maximum width of (1220px). Project covers are (154px) high. The board uses three equal lists, (16px) gaps, (12px) list padding and (10px) gaps between task cards. Cards use (14px) padding.

At widths up to (1279px), the rail narrows to (212px), project cards use two columns, board gaps tighten to (12px), list padding to (10px) and card padding to (12px). Up to (1023px), the sidebar yields to a menu/drawer and main padding becomes (24px). Between (651px) and (760px), lists retain a minimum width of (245px) and scroll horizontally. Up to (650px), project cards stack, main padding becomes (20px 16px), board controls stack, and a three-state selector shows one task list at a time. Mobile cards use (16px) padding; primary board actions, search/select controls and state tabs provide (44px) minimum heights. The five attention filters keep their text and counts in a horizontally scrollable row with (44px) minimum heights. Background thumbnails change from three columns to two.

The project header uses a near-opaque cool surface with (16px) blur, (12px) corners and (16px 18px) padding; its heading is (23px), reducing to (21px) on mobile. The decorative board view bar is hidden.

The board photograph is fixed behind the entire shell and fills the viewport with a centered cover crop. Navigation stays visible above it; project covers reuse the chosen photo. Responsive images provide local (480px), (1600px) and (2400px) WebP sources. Covers and picker thumbnails use the smaller source.

Reproducible review routes, relative to the prototype entry point:
- `index.html?scene=board&wallpaper=valley` — mountain.
- `index.html?scene=board&wallpaper=coast` — coast.
- `index.html?scene=board&wallpaper=abstract` — rain-on-glass abstract photograph.
- Add `&background=1` to open the picker; use `?scene=projects`, `?scene=detail` or `?scene=children` for surrounding surfaces. Check the same content at desktop and mobile widths; routes prepare examples and do not constitute evidence of a passed review.

## Elevation & Depth

Material opacity expresses hierarchy: cards are effectively opaque, lists admit some landscape, and chrome transmits a restrained hint of place. Navigation blur is (22px), top-bar blur (18px), project-header blur (16px), toolbar blur (14px), list blur (12px) and task drawer header blur (16px). Unsupported backdrop filters fall back to opaque cool surfaces.

### Shadow Vocabulary

- **Card contact** (`0 2px 3px #16234212,0 6px 15px #16234208`): resting cards feel placed on the list.
- **Card hover** (`0 3px 5px #16234214,0 10px 24px #16234216`): slightly lifted hover with a (2px) upward move on desktop.
- **List ambient** (`0 8px 24px #0000000a`): a quiet separation from the photograph.
- **Task drawer** (`-12px 0 40px #0002`): lateral panel elevation.
- **Photo picker** (`0 16px 48px #00000026`): centered modal prominence.

**The Material Hierarchy Rule.** Put blur on chrome and list containers; preserve readable, stable task-card interiors.

Card feedback uses (160ms ease-out); ordinary controls use (150ms cubic-bezier(.2,.8,.2,1)). Reduced motion removes card movement and transitions. Mobile hover does not move cards.

## Shapes

Cards, list containers and detail fact groups share gentle rounded corners. Controls are tighter; the centered photo picker is slightly softer. Radius values are normative in frontmatter. Cards use a fine white inset perimeter rather than a dark outline; lists use translucent white borders. Avatars remain circular or compact rounded squares. Avoid excessive pill shapes, decorative single-edge bars and neon outlines.

## Components

### Buttons

Primary actions use periwinkle with white text, compact horizontal padding and restrained hover darkening. Secondary controls use cool gray with navy text, while board-header secondary actions use a pale lavender gray (#eeeff7) that deepens on hover (#e2e4f4). Preserve visible focus rings: ordinary controls inherit a (2px) accent outline at (3px) offset; cards use the dedicated (3px) periwinkle ring. Disabled actions reduce opacity and remove movement. The final board-header primary hover explicitly uses the deeper primary fill with white text, matching other primary actions.

### Chips and filters

Attention filters use text plus counts; selection uses lavender fill and violet ink. Informational and warning tags remain small and readable. Filters do not move a task to another progress state. Mobile task-state buttons show the currently selected list; they are separate from attention filters.

### Cards and lists

Task cards expose ID, title, summary, provenance, ownership/runtime and any explicit attention reason. Resting contact shadows, hover lift, focus outline and a half-opacity rotated drag state create tactile feedback. The drop target uses a pale violet fill and outline. Dragging only reorders within the same list; crossing a list boundary displays guidance. Claim and acceptance actions remain responsible for progress changes. Opening a task reveals the side drawer and full context.

Project cards pair photo covers with neutral metadata. The applied background selection follows the project back to its home cover; the project-level shade affects the board and picker preview, not the home-cover photograph.

### Inputs and fields

White fields use a cool gray border and restrained focus emphasis. Standard fields have (44px) minimum height; compact desktop board controls use (36px). Search includes a leading icon. Required-field errors provide visible text and ARIA associations. Do not rely on placeholder text as the only label.

### Navigation

The desktop rail separates global project navigation from current project context. The selected item uses lavender and violet; hover uses cool gray. Narrow screens expose a native modal drawer through the menu button, with expanded state linked to the drawer. Keep text labels and counts visible. The brand name and board action labels may wrap to accommodate wider monospaced text; preserve the fixed-size brand mark.

### Photo picker and shade

The board-header Change background action opens a native dialog with a large preview, curated photo choices, solid colors, attribution, upload, shade and Apply/Cancel. The desktop preview is (180px) high, reducing to (148px) on mobile. Apply commits the draft background and shade; Cancel leaves the project selection unchanged. Shade ranges from (0–65%) with a (22%) default. It darkens the photograph while cards stay bright. The action footer remains sticky while scrolling. Escape closes the dialog and focus returns to its trigger.

The five bundled choices are real Unsplash stock photographs with photographer/source links: Lake Tekapo (Tobias Keller), Basong Co (sayid he), Mountain lake (Adriel Kloppenburg), Coast (Corey Serravite), and Rain on glass (KC Shum). These are curated local assets, not an Unsplash search API. JPG, PNG and WebP uploads up to (10 MB) use local object URLs, apply only to this page session and are not uploaded or persisted. Failed image decoding/loading produces feedback.

This is an in-memory interaction prototype: refresh resets task data, selected backgrounds and uploaded photos. Connection, runtime, publishing and completion simulations do not establish live service integration. Preserve these limits wherever they affect the meaning of a control or status.

## Do's and Don'ts

### Do:
- **Do** keep porcelain card interiors stable across mountain, coast and abstract photographs.
- **Do** use graded opacity and blur to separate chrome, lists and task content.
- **Do** retain text, source and ownership cues alongside every status color.
- **Do** preserve keyboard focus, native dialog dismissal, responsive list selection and reduced-motion behavior.
- **Do** show photographer credit for bundled photos and page-only limits for uploads.

### Don't:
- **Don't** restore the obsolete dark/lime theme, a green-dominant identity or neon accents.
- **Don't** make task cards transparent enough for background detail to interfere with reading.
- **Don't** describe curated photos as live Unsplash search or page-local uploads as hosted assets.
- **Don't** present card dragging as cross-column progress changes or runtime simulation as a connected AI session.
