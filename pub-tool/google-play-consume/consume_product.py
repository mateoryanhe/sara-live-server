#!/usr/bin/env python3
"""Consume a Google Play one-time product (no server-side grant)."""
import argparse
import json
import sys

from google.oauth2 import service_account
from googleapiclient.discovery import build
from googleapiclient.errors import HttpError

SCOPE = "https://www.googleapis.com/auth/androidpublisher"


def main() -> int:
    p = argparse.ArgumentParser(description="Get order + consume Google Play IAP")
    p.add_argument("--sa-json", required=True, help="Service account JSON file path")
    p.add_argument("--package", default="com.sofie.live")
    p.add_argument("--sku", required=True, help="productId / SKU e.g. coins_60")
    p.add_argument("--order-id", help="GPA order id; fetches purchaseToken via orders.get")
    p.add_argument("--token", help="purchaseToken (skip orders.get if set)")
    p.add_argument("--dry-run", action="store_true", help="get only, no consume")
    args = p.parse_args()

    creds = service_account.Credentials.from_service_account_file(
        args.sa_json, scopes=[SCOPE]
    )
    api = build("androidpublisher", "v3", credentials=creds, cache_discovery=False)

    token = (args.token or "").strip()
    if not token:
        if not args.order_id:
            print("need --order-id or --token", file=sys.stderr)
            return 2
        try:
            order = (
                api.orders()
                .get(packageName=args.package, orderId=args.order_id)
                .execute()
            )
        except HttpError as e:
            print("orders.get failed:", e, file=sys.stderr)
            return 1
        print("order.get:", json.dumps(order, indent=2)[:4000])
        token = (order.get("purchaseToken") or "").strip()
        if not token:
            print("no purchaseToken in order response", file=sys.stderr)
            return 1

    try:
        prod = (
            api.purchases()
            .products()
            .get(packageName=args.package, productId=args.sku, token=token)
            .execute()
        )
    except HttpError as e:
        print("products.get failed:", e, file=sys.stderr)
        return 1
    print(
        "products.get: purchaseState=%s consumptionState=%s orderId=%s"
        % (
            prod.get("purchaseState"),
            prod.get("consumptionState"),
            prod.get("orderId"),
        )
    )
    if prod.get("consumptionState") == 1:
        print("already consumed; user should be able to repurchase this SKU")
        return 0
    if args.dry_run:
        print("dry-run: skip consume")
        return 0
    try:
        api.purchases().products().consume(
            packageName=args.package, productId=args.sku, token=token
        ).execute()
    except HttpError as e:
        print("consume failed:", e, file=sys.stderr)
        return 1
    print("consume OK")
    prod2 = (
        api.purchases()
        .products()
        .get(packageName=args.package, productId=args.sku, token=token)
        .execute()
    )
    print("after consume: consumptionState=%s" % prod2.get("consumptionState"))
    return 0


if __name__ == "__main__":
    sys.exit(main())