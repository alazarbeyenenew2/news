# Medicine Finder — Product Plan

A mobile app that helps people in Ethiopia find which nearby pharmacy has a specific medicine in stock, see its price, and get directions there. Pharmacies list their products and pay a monthly subscription to appear in search results.

---

## 1. Problem

When a doctor prescribes a medicine, people often walk to five or six pharmacies before finding it. Prices also vary widely between pharmacies. There is no single place to check availability and price before leaving home.

## 2. Solution

Three parts:

1. **User app** — search for a medicine, see which pharmacies nearby have it, and navigate there.
2. **Pharmacy app** — pharmacies manage their product list, stock status and subscription.
3. **Admin panel** — the owner (us) approves pharmacies, manages free trials and subscriptions, and monitors reports.

---

## 3. User App Features

### 3.1 Location and Map
- Detect the user's current location via GPS.
- Free map based on **OpenStreetMap** (no Google Maps fees).
- Show nearby pharmacies as pins on the map.

### 3.2 Medicine Search
- Search by medicine name in **Amharic or English**.
- Match both **brand names** and **generic names**.
- Autocomplete suggestions while typing.

### 3.3 Search Results
- List and map view of pharmacies that have the medicine marked as available.
- For each result show: price, distance, open/closed status.
- Sort by distance or price.

### 3.4 Pharmacy Detail Page
- Photo of the pharmacy storefront (so the user recognizes it on the street).
- Photo of the product.
- Phone number, opening hours, address.
- **One-tap call** button to confirm before going.

### 3.5 Directions
- Turn-by-turn route from the user's location to the pharmacy, drawn on the map.
- Uses a free routing engine (OSRM or GraphHopper on OpenStreetMap data).

### 3.6 "Not Available" Report
- After visiting, if the medicine was not there, the user taps **"It wasn't available"** on that product.
- This starts the stock verification flow (see Section 6).

---

## 4. Pharmacy App Features

### 4.1 Registration
- Pharmacy name, owner name, phone number.
- Pharmacy license number and license photo (for verification).
- Location pinned on the map.
- Storefront photo.
- Opening hours.
- Account is inactive until approved by admin.

### 4.2 Product List Management
- Add products: name (brand + generic), price, photo.
- Take a photo directly from the phone camera.
- Edit or delete products.

### 4.3 Stock Status
- **Activate / Deactivate** toggle on each product.
- Deactivated products are hidden from user search immediately.
- Turn back on when restocked.

### 4.4 Stock Verification Notifications
- Receive a push notification when a user reports a product as not available.
- Two buttons in the notification: **"Yes, we have it"** or **"Out of stock"**.

### 4.5 Subscription and Payment
- Monthly subscription paid via **Telebirr** or **Chapa**.
- Shows current plan status, trial end date and next payment date.
- Reminder notifications before payment is due (e.g. 7 days, 3 days, 1 day).
- Payment history and receipts.

---

## 5. Admin Panel Features

### 5.1 Pharmacy Approval
- Review new registrations, license number and license photo.
- Approve or reject.

### 5.2 Free Trial Control
- Set a free trial period per pharmacy (e.g. 1 or 2 months) from the backend.
- Extend or shorten trials manually.

### 5.3 Subscription Enforcement
- When the trial ends and the pharmacy has not paid, the pharmacy is **automatically removed from search results**.
- When they pay, they are **automatically restored**.
- Optional short grace period (e.g. 3 days) before removal.

### 5.4 Reports Monitoring
- View all "not available" reports and how pharmacies responded.
- Flag pharmacies that frequently show wrong stock.

### 5.5 Analytics
- Most searched medicines.
- Medicines searched but not found anywhere (useful demand data).
- Active pharmacies, paying pharmacies, revenue.

---

## 6. Stock Verification Flow

Goal: keep stock data accurate so users don't travel to a pharmacy and find nothing.

1. A user reports **"It wasn't available"** for a product at a pharmacy.
2. The system sends a **notification to the pharmacy owner** for that product.
3. The owner responds:
   - **"Yes, we have it"** → the product **stays visible**.
   - **"Out of stock"** → the product is **deactivated** and hidden from search.
4. If the owner does **not respond** within a set time (e.g. 24 hours), the product is **hidden automatically** until the owner reactivates it.
5. To prevent abuse, a single report triggers the notification, but auto-hiding without a response can require reports from **2 or more different users** (configurable in admin).
6. If a pharmacy confirms "we have it" but keeps getting reports, admin is alerted to review it.

---

## 7. Business Model

- **Users:** free.
- **Pharmacies:** monthly subscription.
- **Free trial:** 1–2 months to onboard pharmacies, set per pharmacy by admin.
- **Unpaid:** removed from listings until payment.
- Possible later revenue: featured listings ("top of results"), demand data reports for distributors.

---

## 8. Technology Stack (Proposed)

| Part | Technology |
|---|---|
| Mobile apps (user + pharmacy) | Flutter (Android and iOS from one codebase) |
| Backend API | Node.js or Python (FastAPI) |
| Database | PostgreSQL + PostGIS (fast "nearest pharmacy" queries) |
| Map tiles | OpenStreetMap |
| Routing / directions | OSRM or GraphHopper (self-hosted, free) |
| Search | PostgreSQL full-text search, later Meilisearch |
| Push notifications | Firebase Cloud Messaging |
| Payments | Telebirr, Chapa |
| Image storage | S3-compatible object storage |
| Admin panel | Web app (React or similar) |

---

## 9. Development Phases

### Phase 1 — MVP
- User: location, map, search, results, pharmacy page, call button, directions.
- Pharmacy: registration, product list, activate/deactivate.
- Admin: approve pharmacies, set free trial.

### Phase 2 — Accuracy and Payment
- "Not available" reports and stock verification flow.
- Telebirr / Chapa subscription payments.
- Automatic removal and restore based on payment.

### Phase 3 — Growth
- Analytics dashboard.
- Featured listings.
- Amharic/English brand-to-generic medicine database improvements.

---

## 10. Risks and Considerations

- **Data accuracy:** handled by the stock verification flow in Section 6.
- **Pharmacy adoption:** start with free trials in one area of Addis Ababa (e.g. Bole) before expanding.
- **Regulation:** the app does not sell medicine, it only shows availability. Still, confirm requirements with the Ethiopian Food and Drug Authority (EFDA) before launch.
- **Prescription medicines:** show availability only; dispensing stays with the pharmacy.
- **Fake reports:** handled by requiring multiple users before auto-hiding.
