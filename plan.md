# Clothing Rental Platform — Product Plan

A Telegram Mini App where people in Ethiopia rent clothes for special occasions instead of buying them. Rental shops and individual owners list their clothes, customers browse and book them inside Telegram, and a super admin manages the whole platform.

It covers Habesha kemis and all other occasion wear: traditional, wedding, formal, event clothes and accessories.

---

## 1. Problem

- Special-occasion clothes are expensive and worn only once or twice a year (weddings, Timket, Meskel, Enkutatash, Fasika, graduations, engagements).
- Rental shops exist, but customers find them only by walking around or through scattered Telegram/TikTok posts, with no way to see what is actually available on their date.
- Owners have no simple tool to show their collection and track which items are rented.

## 2. Solution

A rental marketplace built as a **Telegram Mini App**, so customers don't need to install anything — almost everyone already uses Telegram.

---

## 3. User Types

| Role | Who | Where they use it | Main job |
|---|---|---|---|
| **Customer** (normal user) | People who want to rent clothes | Telegram Mini App | Browse, book and pay for rentals |
| **Renter** (shop / owner) | Rental shops and individuals who rent out their clothes | Telegram Mini App (renter mode) + optional web dashboard | Post, edit, remove items and manage their status |
| **Super Admin** | Platform owner | Web admin panel | Manage customers, renters, listings, orders and payments |

Roles are tied to the user's Telegram account. One Telegram account can be a customer and, after approval, also a renter.

---

## 4. Shop-Standard Interface

The customer side follows the layout people already know from standard online shops.

### 4.1 Bottom Navigation
**Home · Categories · Wishlist · My Rentals · Profile**

### 4.2 Home
- Search bar at the top.
- Banner carousel (seasonal campaigns: "Timket Collection", "Wedding Season").
- Category shortcuts with icons.
- Sections: *Trending*, *New Arrivals*, *For the Upcoming Holiday*, *Top Shops*.

### 4.3 Product Listing (Grid)
- Two-column product grid with cards.
- Each card: main photo, name, rental price per day/period, size, shop name, rating, wishlist heart.
- "Rented" or "Unavailable" badge when not bookable.
- **Filter:** category, occasion, size, color, price range, location, available on date.
- **Sort:** popular, newest, price low→high, price high→low, nearest.

### 4.4 Product Detail
- Swipeable image gallery with zoom.
- Name, rental price, deposit, status badge.
- Size and exact measurements (chest, waist, hips, length).
- Fabric, color, condition, description.
- Availability calendar.
- Shop card (name, rating, location, "View shop").
- Reviews.
- "Similar items" section.
- Sticky bottom bar: **Add to Wishlist** and **Rent Now**.

### 4.5 Shop Page
- Shop banner, logo, name, rating, location, phone.
- All items from that shop in the same grid layout.

### 4.6 Checkout
- Select rental dates.
- Pickup or delivery.
- Order summary: rental fee, deposit, service fee, total.
- Payment.
- Order confirmation screen.

### 4.7 My Rentals (Orders)
- Tabs: **Upcoming · Active · Completed · Cancelled**.
- Order detail with status timeline: *Booked → Picked up → Returned → Deposit refunded*.

### 4.8 Profile
- Telegram name and photo (from Telegram).
- Phone number (shared via Telegram's contact request).
- Saved measurements.
- Language: Amharic / English.
- "Become a renter" button.

### 4.9 Design
- Follows Telegram's theme (light/dark) using Telegram's theme colors.
- Uses Telegram's native Main Button and Back Button where possible.
- Mobile-first; fast-loading compressed images.

---

## 5. Customer Features

- Open the app from the bot or a shared link; login is automatic through Telegram (no password).
- Browse, search, filter and sort.
- Wishlist.
- Book items for specific dates (no double booking).
- Pay rental fee and deposit.
- Notifications **inside Telegram via the bot**: booking confirmed, pickup reminder, return reminder, deposit refunded.
- Rate and review the item and the shop after return.
- Share an item to a Telegram chat.

---

## 6. Renter (Shop / Owner) Features

### 6.1 Registration
- Apply from the Mini App: shop or personal name, phone, location on map, ID / business license photo, shop logo and banner.
- Account stays pending until the super admin approves it.

### 6.2 Post Items
- Upload multiple photos from camera or gallery.
- Name, category, occasion, size, measurements, color, fabric, condition, description.
- Rental price per period (e.g. 1 day, 3 days, 7 days) and deposit amount.

### 6.3 Edit and Remove Items
- Edit any field, replace photos.
- Remove (delete) an item; items with active or upcoming bookings cannot be deleted until those finish.

### 6.4 Item Status
Each item has a status that the renter changes with one tap:

| Status | Meaning | Visible to customers? | Bookable? |
|---|---|---|---|
| **Available** | Ready to rent | Yes | Yes |
| **Reserved** | Booked for upcoming dates | Yes | Other dates only |
| **Rented** | Currently with a customer | Yes, with badge | Other dates only |
| **Cleaning** | Being cleaned after return | Yes, with badge | From the expected ready date |
| **Under repair** | Damaged, being fixed | No | No |
| **Hidden** | Temporarily removed by renter | No | No |

Reserved and Rented are set automatically by bookings; the renter can also set them manually for walk-in customers who rented in the shop.

### 6.5 Orders
- New booking notifications through the Telegram bot.
- Accept or decline requests (or enable instant booking).
- Mark as **Picked up** and **Returned**.
- Condition photos at pickup and return.
- Open a damage claim with photos.

### 6.6 Dashboard
- Total items, items rented now, upcoming bookings.
- Earnings this month, total earnings.
- Most rented items.
- Payout history.

---

## 7. Super Admin Features (Web Panel)

### 7.1 Dashboard
- Total customers, renters, items, active rentals, revenue.
- Charts: rentals over time, top categories, top shops.

### 7.2 Customer Management
- List, search and view customers.
- View a customer's rental history.
- Suspend or ban customers.

### 7.3 Renter Management
- Approve or reject renter applications (review ID / license).
- Suspend, ban or reactivate renters.
- Set commission rate per renter (default or custom).
- Verified badge for trusted shops.

### 7.4 Listing Management
- View all items, filter by renter, category or status.
- Hide or remove items that break the rules.

### 7.5 Orders and Disputes
- View all orders and their status.
- Handle damage claims: compare pickup and return photos, decide deposit deduction.

### 7.6 Content
- Manage categories and occasions.
- Manage home banners and featured sections.
- Featured items and featured shops.

### 7.7 Payments
- Commission collected, payouts to renters, deposits held and refunded.

### 7.8 Admin Roles
- Super admin can add staff admins with limited permissions (e.g. support only, listings only).

---

## 8. Clothing Categories

- **Traditional:** Habesha kemis, men's traditional attire, netela and gabi, regional cultural attire, children's traditional, couple-matching sets.
- **Wedding and formal:** wedding dresses, bridesmaid dresses, kelekel outfits, suits and tuxedos, groomsmen sets.
- **Events:** evening dresses, graduation outfits, engagement and photoshoot outfits, corporate wear.
- **Accessories:** traditional jewelry, shoes, bags, shawls.

Categories are managed by the super admin, so new ones can be added without an app update.

---

## 9. Trust and Safety

- Renters are verified by the super admin before they can post.
- Customers share their phone number through Telegram before their first booking.
- Refundable deposit on every rental.
- Condition photos at pickup and return as evidence.
- Damage rules: cleaning fee for stains, repair cost for damage, full deposit for loss.
- Late return fee per day.
- Ratings for both shops and customers; repeated problems lead to suspension.

---

## 10. Business Model

- **Commission** on every rental (e.g. 15–20%), adjustable per renter.
- **Service fee** per booking paid by customer.
- **Featured placement** for shops and items (paid).
- **Optional:** monthly subscription for shops with many items.
- Launch offer: zero commission for the first months to attract renters.

---

## 11. Payments

- Telebirr and Chapa, opened from the Mini App.
- Rental fee goes to the renter (minus commission) after pickup.
- Deposit refunded after the renter confirms a good return.
- **Note:** holding deposits may require approval from the National Bank of Ethiopia. For the MVP, the renter can collect the deposit directly at pickup and the app only records it.

---

## 12. Technology Stack (Proposed)

| Part | Technology |
|---|---|
| Customer + renter Mini App | React (Vite) + Telegram Web App SDK |
| UI | Tailwind CSS, Telegram theme variables |
| Telegram bot | grammY or Telegraf (Node.js) — opens the Mini App and sends notifications |
| Backend API | Node.js (NestJS or Express) |
| Auth | Telegram Mini App `initData` verified on the server, role-based access (customer / renter / admin) |
| Database | PostgreSQL |
| Search | PostgreSQL full-text search, later Meilisearch |
| Image storage | S3-compatible storage with compression and thumbnails |
| Super admin panel | React web app (separate from Mini App), email + password + 2FA |
| Payments | Telebirr, Chapa |
| Hosting | Any VPS or cloud with HTTPS (required by Telegram) |

### Main data tables
`users`, `renters`, `items`, `item_photos`, `categories`, `bookings`, `payments`, `deposits`, `reviews`, `wishlists`, `damage_claims`, `admins`, `banners`

---

## 13. Development Phases

### Phase 1 — MVP
- Telegram bot + Mini App with Telegram login.
- Customer: home, categories, grid, filters, product detail, wishlist, booking, My Rentals.
- Renter: registration, post / edit / remove items, change status, see bookings.
- Super admin: approve renters, manage users and renters, manage categories.
- Bot notifications for bookings.
- Payments recorded; deposit collected at pickup.

### Phase 2 — Payments and Trust
- Telebirr / Chapa online payment.
- Condition photos, damage claims, disputes.
- Reviews and ratings.
- Renter dashboard and earnings.

### Phase 3 — Growth
- Featured placement and banners.
- Delivery option.
- Diaspora: pay in USD by card, book before arriving.
- Web version of the shop outside Telegram.

---

## 14. Launch Strategy

- Launch 3–4 weeks before a major holiday (Timket, Meskel, Enkutatash) or wedding season.
- Onboard existing rental shops first, they already have stock.
- Share item links directly in Telegram groups and channels; every item has a shareable link that opens in the Mini App.
- Start in Addis Ababa, then expand to other cities.

---

## 15. Risks and Considerations

- **Off-platform deals:** counter with ratings, deposit protection and visibility only available inside the app.
- **Stale status:** remind renters through the bot to update items that were picked up or returned.
- **Fit problems:** exact measurements on every item.
- **Telegram dependency:** keep the backend independent so a web or mobile app can be added later.
- **Regulation:** check licensing for holding deposits.
