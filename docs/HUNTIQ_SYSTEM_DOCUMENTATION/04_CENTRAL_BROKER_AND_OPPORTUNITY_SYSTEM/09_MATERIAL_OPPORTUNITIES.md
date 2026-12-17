# Material Opportunities

**Document ID:** 04/09_MATERIAL_OPPORTUNITIES  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Definition

Material opportunities are those involving a **physical asset** — a product to be bought/sold or a property to be rented. These are the highest-volume and most commercially significant listing type on HUNTIQ.

## SYS_PROD: Physical Products

Products for sale or exchange. Includes new and used goods across all physical product categories in the taxonomy:

- Electronics (phones, laptops, appliances)
- Vehicles (cars, motorcycles, trucks)
- Real estate (land for sale, properties)
- Agriculture (crops, livestock, farming equipment)
- Fashion (clothing, accessories, footwear)
- Furniture and home goods
- Food and beverages (packaged goods)
- Industrial and construction materials
- Medical devices and equipment
- Sports equipment

**Transaction model:** Buyer pays seller directly after broker-mediated connection. HUNTIQ earns commission.

**Key attributes:** price, condition (new/used/refurbished), quantity, delivery_available.

## SYS_PROD: Rental Properties

Property listings where the asset is rented rather than sold. Includes:

- Residential: apartments, houses, rooms, villas
- Commercial: shops, offices, warehouses
- Agricultural land: plots for farming
- Event venues: halls, ceremony spaces
- Storage: garages, storage units

**Transaction model:** Renter pays landlord a recurring rent. HUNTIQ earns commission at lead acceptance.

**Key attributes:** price_period (monthly/weekly/daily), furnished/unfurnished, bedrooms, bathrooms, amenities.

## Broker Flow for Material Opportunities

1. Seller creates listing with accurate price, condition, images, and location
2. Buyer finds listing through search
3. Buyer initiates lead
4. Seller reviews and responds
5. Contact exchanged on acceptance
6. Physical inspection and negotiation happen off-platform
7. Transaction completed (product delivered, payment made, or rental agreement signed)
8. Seller marks lead as completed on HUNTIQ
9. Commission event recorded

## Commission on Material Opportunities

Material opportunities typically carry the highest commission rates because:
- Transaction values are highest (products, properties)
- The broker's value add (trust, mediation) is most significant for high-value transactions
- Risk of fraud is higher, justifying the platform's intermediary role

Commission rates vary by category and tier. Detailed rate tables are in the admin financial settings.
