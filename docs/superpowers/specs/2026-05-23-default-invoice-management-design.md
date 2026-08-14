# Default Invoice Management Migration Design

## Purpose

Move the existing invoice management user experience into the `web/default` frontend route system while keeping old classic links working.

The migrated page should be a native default-frontend feature, not a wrapper around the classic Semi UI implementation. It must use the current default stack: TanStack Router, React Query, React Table/DataTable, react-hook-form, zod, shared UI components, and the existing i18n model.

## Current Context

The backend invoice API already exists:

- `GET /api/user/invoices?p=&page_size=`
- `POST /api/user/invoices`
- `GET /api/user/invoices/:id`

The classic frontend has invoice management under `/console/invoice`. The default frontend uses file-based TanStack Router routes, with authenticated pages under `web/default/src/routes/_authenticated`. It also already has compatibility redirect routes such as:

- `web/default/src/routes/console/log.tsx` -> `/usage-logs`
- `web/default/src/routes/console/topup.tsx` -> `/wallet`

The default sidebar has a Personal group with Wallet and Profile entries. Sidebar visibility is controlled by admin and user sidebar module configuration, but the invoice module is not currently mapped in default.

## Approved Direction

Use `/invoices` as the primary default frontend route and add `/console/invoice` as a compatibility redirect.

This keeps default navigation aligned with the new route style while preserving old links from the classic frontend.

## Route And Navigation Design

Add the primary authenticated route:

- `web/default/src/routes/_authenticated/invoices/index.tsx`
- Route path: `/invoices`
- Component: `Invoices` from `web/default/src/features/invoices`

Add the compatibility redirect:

- `web/default/src/routes/console/invoice.tsx`
- Route path: `/console/invoice`
- Redirect target: `/invoices`

Do not manually edit `web/default/src/routeTree.gen.ts`. Let the router tooling update it through the normal build/typecheck flow.

Add a Personal sidebar entry:

- Title: `Invoice Management`
- URL: `/invoices`
- Icon: `FileText`
- Configuration mapping: `personal.invoice`

Update default sidebar configuration in both places that own defaults and route-to-module mapping:

- `web/default/src/hooks/use-sidebar-config.ts`
- `web/default/src/features/system-settings/maintenance/config.ts`

The new `personal.invoice` field must default to visible for existing installations where saved sidebar JSON does not yet contain it. Admin configuration and user configuration should both be able to hide it after migration.

## Feature Structure

Create a new default feature folder:

- `web/default/src/features/invoices/index.tsx`
- `web/default/src/features/invoices/api.ts`
- `web/default/src/features/invoices/types.ts`
- `web/default/src/features/invoices/constants.ts`
- `web/default/src/features/invoices/lib/format.ts`
- `web/default/src/features/invoices/lib/errors.ts`
- `web/default/src/features/invoices/lib/form.ts`
- `web/default/src/features/invoices/components/invoices-table.tsx`
- `web/default/src/features/invoices/components/invoices-columns.tsx`
- `web/default/src/features/invoices/components/dialogs/invoice-request-dialog.tsx`
- `web/default/src/features/invoices/components/dialogs/invoice-detail-dialog.tsx`

Keep boundaries narrow:

- `api.ts` owns HTTP calls.
- `types.ts` owns API response and row/detail types.
- `lib/form.ts` owns zod schemas, defaults, and payload transforms.
- `lib/format.ts` owns display formatting for money, quota, time, payment method, title type, invoice type, and status.
- `lib/errors.ts` owns backend invoice error normalization.
- Components own rendering and interaction state.

## Page UX

The page uses `SectionPageLayout` with:

- Title: `Invoice Management`
- Description: a short explanation that successful top-up orders can be invoiced and submitted requests can be reviewed.
- Content: paginated invoice table.

The table columns match the classic business surface:

- Order number
- Paid amount
- Top-up quota
- Payment method
- Completed time
- Invoice status
- Actions

Rows with no submitted invoice show a status like `Available` and an action button `Request Invoice`. Rows with an invoice show `Submitted` and an action button `View Details`.

The table should use existing default `DataTablePage`, `DataTableColumnHeader`, `StatusBadge`, copyable display helpers where appropriate, and responsive table behavior. It should not introduce Semi UI.

## Request Dialog

The request dialog opens from an uninvoiced top-up row and includes:

- Order summary: order number, paid amount, top-up quota.
- Title type: `personal` or `company`.
- Invoice type: `normal` or `special`.
- Buyer name.
- Tax ID for company invoices.
- Registered address, registered phone, bank name, and bank account for company invoices.
- Receiving email.
- Remark.

Behavior:

- Default title type is `personal`.
- Default invoice type is `normal`.
- Personal title cannot submit `special`.
- Switching to personal resets invoice type to `normal` and clears company-only fields.
- Company normal invoice requires buyer name, tax ID, and email.
- Company special invoice additionally requires registered address, registered phone, bank name, and bank account.
- Submit success closes the dialog, shows a success toast, and refreshes the current table page.

Use `react-hook-form` with a zod resolver. Frontend validation is a usability layer; backend validation remains authoritative.

## Detail Dialog

The detail dialog opens from an invoiced row and fetches fresh details with `GET /api/user/invoices/:id`.

Display:

- Application status.
- Order number.
- Invoice type.
- Title type.
- Invoice title / buyer name.
- Tax ID.
- Registered address.
- Registered phone.
- Bank name.
- Bank account.
- Receiving email.
- Remark.

Use the default dialog component and compact description/list styling. Empty optional values render as `-`.

## Data Flow

The table uses React Query with a key based on page, page size, and a local refresh counter. It calls `GET /api/user/invoices` and reads `data.items` plus `data.total`.

The request dialog posts the transformed payload to `POST /api/user/invoices`.

The detail dialog fetches on open when `invoice_id` is available. Closing the dialog clears the selected invoice ID and detail state.

Expected API shapes are derived from the existing backend structs:

- `InvoiceTopUpRow`: top-up ID, user ID, amount, money, trade number, payment method, create/complete time, status, invoice-applied flag, invoice ID, invoice status.
- `Invoice`: invoice ID, user ID, top-up ID, order snapshot fields, title fields, email, remark, status, created/updated timestamps.
- `InvoiceCreateRequest`: top-up ID and invoice form fields.

## Error Handling

Normalize invoice API errors in `features/invoices/lib/errors.ts`.

The error layer should:

- Return a translated fallback when the backend message is empty.
- Preserve recognized backend business messages through `t(message)`.
- Convert field length messages into a readable translated message when possible.
- Fall back to the raw translated backend message when no special handling is needed.

Because existing backend invoice messages have historical encoding issues, this migration should remain compatible with current responses and avoid backend changes unless implementation finds a blocking frontend-only issue.

## Internationalization

All visible text uses `useTranslation()` and `t('...')`.

Add or sync translation keys for the new default invoice UI across default locale files using the existing i18n tooling if implementation introduces new keys.

Primary keys include:

- `Invoice Management`
- `View and request invoices for completed top-up orders`
- `Request Invoice`
- `View Details`
- `Available`
- `Submitted`
- `Invoice Details`
- `Title Type`
- `Personal`
- `Company`
- `Invoice Type`
- `Normal Invoice`
- `Special VAT Invoice`
- `Buyer Name`
- `Tax ID`
- `Registered Address`
- `Registered Phone`
- `Bank Name`
- `Bank Account`
- `Receiving Email`
- `Remark`

## Out Of Scope

This migration does not add backend invoice features. It does not implement:

- Admin invoice processing.
- Invoice status transitions beyond the existing submitted state.
- Invoice PDF generation.
- Tax platform integration.
- Email delivery.
- Export.
- Editing, deleting, or revoking an invoice request.
- Merging multiple top-up orders into one invoice.

## Testing And Verification

Implementation must verify at least:

- `cd web/default && bun run typecheck`
- `cd web/default && bun run build`

If invoice form utilities or error normalization become non-trivial, add focused tests for those utilities using the existing frontend test pattern. If the repo has no suitable test runner for the default frontend utilities, document that gap and rely on typecheck/build plus manual browser verification.

Manual verification should cover:

- `/invoices` renders behind authenticated layout.
- `/console/invoice` redirects to `/invoices`.
- Sidebar shows `Invoice Management` under Personal by default.
- Sidebar admin/user module config can hide `personal.invoice`.
- Table pagination calls the invoice list API.
- Uninvoiced rows open the request dialog.
- Personal invoice submission blocks special invoice.
- Company normal invoice requires tax ID.
- Company special invoice requires registered address, registered phone, bank name, and bank account.
- Successful submission refreshes the table.
- Invoiced rows open the detail dialog.
- Mobile viewport does not overflow or overlap text.

Known broader repository verification from the prior merge found unrelated failures in some lint/static commands. Do not claim those pass unless rerun and confirmed during implementation.

## Risks

| Risk | Mitigation |
| --- | --- |
| Route compatibility breaks old links | Add `/console/invoice` redirect using the same pattern as existing default compatibility routes. |
| Sidebar entry ignores saved admin/user config | Add `personal.invoice` to defaults and URL mapping so missing saved fields default visible and explicit false hides it. |
| Classic UI patterns leak into default | Build native default components and do not import Semi UI. |
| Backend encoding issues surface as poor toasts | Keep a focused error normalization layer and use translated fallbacks. |
| Table behavior diverges from default conventions | Reuse existing DataTable and route search pagination patterns. |

## Acceptance Criteria

The migration is complete when:

- `/invoices` is the primary authenticated default invoice page.
- `/console/invoice` redirects to `/invoices`.
- Personal sidebar includes a configurable Invoice Management entry.
- Users can list invoiceable top-up orders, request invoices, and view submitted invoice details.
- The implementation uses default frontend components and no Semi UI.
- Typecheck and build for `web/default` pass, or any failure is proven unrelated and documented with exact output.
