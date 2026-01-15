#!/bin/bash

# Stripe Product & Price Setup Script
# This script creates the Personal and Team products with their prices in Stripe

set -e

echo "🎨 Creating Ryva Billing Products in Stripe"
echo "==========================================="
echo ""

# Check if Stripe CLI is installed and authenticated
if ! command -v stripe >/dev/null 2>&1; then
    echo "❌ Stripe CLI is not installed"
    echo "Install with: brew install stripe/stripe-cli/stripe"
    exit 1
fi

if ! stripe config --list >/dev/null 2>&1; then
    echo "❌ Stripe CLI is not authenticated"
    echo "Run: stripe login"
    exit 1
fi

echo "✅ Stripe CLI is ready"
echo ""

# Create Personal Plan Product
echo "📦 Creating Personal Plan product..."
PERSONAL_PRODUCT=$(stripe products create \
  --name="Personal Plan" \
  --description="Perfect for individuals and small projects" \
  --statement-descriptor="RYVA PERSONAL" \
  --format=json 2>/dev/null)

PERSONAL_PRODUCT_ID=$(echo "$PERSONAL_PRODUCT" | grep -o '"id": "prod_[^"]*"' | cut -d'"' -f4)
echo "   ✅ Product created: $PERSONAL_PRODUCT_ID"

# Create Personal Plan Price ($20/month)
echo "💰 Creating Personal Plan price ($20/month)..."
PERSONAL_PRICE=$(stripe prices create \
  --product="$PERSONAL_PRODUCT_ID" \
  --currency=usd \
  --unit-amount=2000 \
  --recurring[interval]=month \
  --nickname="Personal Monthly" \
  --format=json 2>/dev/null)

PERSONAL_PRICE_ID=$(echo "$PERSONAL_PRICE" | grep -o '"id": "price_[^"]*"' | cut -d'"' -f4)
echo "   ✅ Price created: $PERSONAL_PRICE_ID"
echo ""

# Create Team Plan Product
echo "📦 Creating Team Plan product..."
TEAM_PRODUCT=$(stripe products create \
  --name="Team Plan" \
  --description="Best for growing teams and businesses" \
  --statement-descriptor="RYVA TEAM" \
  --format=json 2>/dev/null)

TEAM_PRODUCT_ID=$(echo "$TEAM_PRODUCT" | grep -o '"id": "prod_[^"]*"' | cut -d'"' -f4)
echo "   ✅ Product created: $TEAM_PRODUCT_ID"

# Create Team Plan Price ($75/month)
echo "💰 Creating Team Plan price ($75/month)..."
TEAM_PRICE=$(stripe prices create \
  --product="$TEAM_PRODUCT_ID" \
  --currency=usd \
  --unit-amount=3000 \
  --recurring[interval]=month \
  --nickname="Team Monthly" \
  --format=json 2>/dev/null)

TEAM_PRICE_ID=$(echo "$TEAM_PRICE" | grep -o '"id": "price_[^"]*"' | cut -d'"' -f4)
echo "   ✅ Price created: $TEAM_PRICE_ID"
echo ""

# Display results
echo "==========================================="
echo "✅ Products and Prices Created Successfully!"
echo "==========================================="
echo ""
echo "📋 Configuration Summary:"
echo ""
echo "Personal Plan:"
echo "  Product ID: $PERSONAL_PRODUCT_ID"
echo "  Price ID:   $PERSONAL_PRICE_ID"
echo "  Amount:     $20/month"
echo ""
echo "Team Plan:"
echo "  Product ID: $TEAM_PRODUCT_ID"
echo "  Price ID:   $TEAM_PRICE_ID"
echo "  Amount:     $75/month"
echo ""
echo "==========================================="
echo "🔧 Next Steps: Update Environment Variables"
echo "==========================================="
echo ""
echo "1. Update Backend (.env):"
echo "   Add these lines to: apps/api/.env"
echo ""
echo "STRIPE_PERSONAL_PRICE_ID=$PERSONAL_PRICE_ID"
echo "STRIPE_TEAM_PRICE_ID=$TEAM_PRICE_ID"
echo ""
echo "2. Restart your backend server to pick up the new price IDs"
echo ""
echo "3. Test the billing flow:"
echo "   - Go to Settings → Billing"
echo "   - Click 'Upgrade Plan'"
echo "   - Select a plan"
echo "   - Complete checkout with test card: 4242 4242 4242 4242"
echo ""
echo "==========================================="
echo ""

# Optionally update the .env file automatically
read -p "Would you like to automatically update apps/api/.env? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo ""
    echo "📝 Updating apps/api/.env..."

    # Backup existing .env
    cp apps/api/.env apps/api/.env.backup
    echo "   ✅ Backup created: apps/api/.env.backup"

    # Update or add STRIPE_PERSONAL_PRICE_ID
    if grep -q "^STRIPE_PERSONAL_PRICE_ID=" apps/api/.env; then
        sed -i.tmp "s|^STRIPE_PERSONAL_PRICE_ID=.*|STRIPE_PERSONAL_PRICE_ID=$PERSONAL_PRICE_ID|" apps/api/.env
        rm apps/api/.env.tmp
        echo "   ✅ Updated STRIPE_PERSONAL_PRICE_ID"
    else
        echo "STRIPE_PERSONAL_PRICE_ID=$PERSONAL_PRICE_ID" >> apps/api/.env
        echo "   ✅ Added STRIPE_PERSONAL_PRICE_ID"
    fi

    # Update or add STRIPE_TEAM_PRICE_ID
    if grep -q "^STRIPE_TEAM_PRICE_ID=" apps/api/.env; then
        sed -i.tmp "s|^STRIPE_TEAM_PRICE_ID=.*|STRIPE_TEAM_PRICE_ID=$TEAM_PRICE_ID|" apps/api/.env
        rm apps/api/.env.tmp
        echo "   ✅ Updated STRIPE_TEAM_PRICE_ID"
    else
        echo "STRIPE_TEAM_PRICE_ID=$TEAM_PRICE_ID" >> apps/api/.env
        echo "   ✅ Added STRIPE_TEAM_PRICE_ID"
    fi

    echo ""
    echo "✅ Environment variables updated!"
    echo "⚠️  Please restart your backend server to load the new configuration"
    echo ""
fi

echo "🎉 Setup Complete!"
echo ""
echo "View your products in Stripe Dashboard:"
echo "https://dashboard.stripe.com/test/products"
echo ""
