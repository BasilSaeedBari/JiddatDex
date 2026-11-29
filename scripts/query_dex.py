#!/usr/bin/env python3
"""Quick zero-dependency CLI search tool for JiddatDex.

Usage examples:
  py scripts/query_dex.py STM32
  py scripts/query_dex.py LM358 --mounting Through-Hole
  py scripts/query_dex.py --category gate_driver_ic
  py scripts/query_dex.py --store digilog_pk
"""
import argparse
import json
from pathlib import Path

DATA_PATH = Path(__file__).resolve().parent.parent / "data" / "listings.json"


def main():
    parser = argparse.ArgumentParser(description="Search JiddatDex Pakistan electronics listings.")
    parser.add_argument("terms", nargs="*", help="Search keywords (matched across part, title, package, specs, store)")
    parser.add_argument("--category", help="Filter by category slug or substring")
    parser.add_argument("--store", help="Filter by store_id or store_name substring")
    parser.add_argument("--mounting", help="Filter by mounting_type (Through-Hole, SMD, Module)")
    parser.add_argument("--all", action="store_true", help="Include out-of-stock listings")
    parser.add_argument("--limit", type=int, default=40, help="Max rows to display (default: 40)")
    args = parser.parse_args()

    data = json.loads(DATA_PATH.read_text(encoding="utf-8"))
    rows = data["listings"]

    matches = []
    for r in rows:
        if not args.all and not r["in_stock"]:
            continue
        if args.category and args.category.lower() not in r["category"].lower():
            continue
        if args.store and args.store.lower() not in f"{r['store_id']} {r['store_name']}".lower():
            continue
        if args.mounting and args.mounting.lower() not in r["mounting_type"].lower():
            continue
        blob = " ".join([
            r["part_number"], r["product_title"], r["package"],
            r["specs_summary"], r["category_label"], r["store_name"],
        ]).lower()
        if all(t.lower() in blob for t in args.terms):
            matches.append(r)

    matches.sort(key=lambda x: (not x["in_stock"], x["price_pkr"] is None, x["price_pkr"] or 999999))
    print(f"Found {len(matches)} matching listings:\n")
    print(f"{'Part':<18} | {'Price':<9} | {'Mount':<12} | {'Store':<20} | {'Title'}")
    print("-" * 112)
    for m in matches[:args.limit]:
        pr = f"Rs {m['price_pkr']}" if m["price_pkr"] is not None else "POR"
        print(f"{m['part_number'][:18]:<18} | {pr:<9} | {m['mounting_type'][:12]:<12} | {m['store_name'][:20]:<20} | {m['product_title'][:44]}")


if __name__ == "__main__":
    main()
