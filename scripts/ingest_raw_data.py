#!/usr/bin/env python3
"""
Merge Raw_Data_Dumb/MIN_Delta-Initial Costing.xlsx (Karachi physical markets,
local market names, fasteners, bearings, extrusions, 3D printing hardware) into
the normalized data/ files (stores.json, listings.json, parts_index.json + CSVs).
"""

import csv
import json
import re
from collections import defaultdict
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DATA_DIR = ROOT / "data"
RAW_DIR = ROOT / "Raw_Data_Dumb"
TODAY = "2026-12-26"

# Map fine-grained electronics categories + new mechanical/3D-printing categories
# into JiddatDex's 8 top-level UI categories.
GROUP_MAP = {
    # Electronics & ICs
    "mcu_dev_board": ("electronics", "Electronics & ICs"),
    "microcontroller_ic": ("electronics", "Electronics & ICs"),
    "mosfet_n_channel": ("electronics", "Electronics & ICs"),
    "mosfet_p_channel": ("electronics", "Electronics & ICs"),
    "mosfet_module": ("electronics", "Electronics & ICs"),
    "regulator_smps_pmic": ("electronics", "Electronics & ICs"),
    "logic_fpga_ic": ("electronics", "Electronics & ICs"),
    "op_amp_inamp_ic": ("electronics", "Electronics & ICs"),
    "gate_driver_ic": ("electronics", "Electronics & ICs"),
    "mixed_signal_ic": ("electronics", "Electronics & ICs"),
    "current_sense": ("electronics", "Electronics & ICs"),
    "comparator_ic": ("electronics", "Electronics & ICs"),
    "optocoupler_isolator": ("electronics", "Electronics & ICs"),
    "audio_rf_mobile_ic": ("electronics", "Electronics & ICs"),
    "interface_ic": ("electronics", "Electronics & ICs"),
    "sensor_module": ("electronics", "Electronics & ICs"),
    "electronics_3d_printer": ("electronics", "Electronics & ICs"),
    # Motors & Motion
    "motor_driver_module": ("motors", "Motors & Motion"),
    "motor_driver_ic": ("motors", "Motors & Motion"),
    "stepper_motor": ("motors", "Motors & Motion"),
    "motion_belt_pulley": ("motors", "Motors & Motion"),
    # Bearings & Hardware
    "bearing_linear": ("bearings_hardware", "Bearings & Hardware"),
    "fastener_hardware": ("bearings_hardware", "Bearings & Hardware"),
    "pneumatic_fitting": ("bearings_hardware", "Bearings & Hardware"),
    # Extrusions & Frame
    "extrusion_frame": ("extrusions_frame", "Extrusions & Frame"),
    # Wiring & Power
    "power_supply": ("wiring_power", "Wiring & Power"),
    "wiring_connector": ("wiring_power", "Wiring & Power"),
    # 3D Printing & Toolhead
    "hotend_extruder": ("printing_toolhead", "3D Printing & Toolhead"),
    "cooling_fan": ("printing_toolhead", "3D Printing & Toolhead"),
    "filament_bed": ("printing_toolhead", "3D Printing & Toolhead"),
    # PCB, Soldering & Tools
    "programmer_tool": ("pcb_tools", "PCB, Soldering & Tools"),
    "workshop_tool": ("pcb_tools", "PCB, Soldering & Tools"),
    # Fabrication Services
    "fabrication_service": ("fabrication", "Fabrication Services"),
}

# Verified vendors extracted from Raw_Data_Dumb/MIN_Delta-Initial Costing.xlsx
# + Karachi physical markets seeded per spec (Regal, Hashoo/Coop, Plaza, Saddar).
NEW_STORES = [
    {
        "store_id": "ma_bearing_center",
        "store_name": "M.A Bearing Center",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Gul Plaza / Saddar",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923332249541",
        "contact_name": "Munawar Ahmed",
        "maps_url": "https://www.google.com/maps/search/M.A+Bearing+Center+Gul+Plaza+Karachi",
        "specialty": "Precision miniature, flanged & linear bearings (LM8UU, F695, F623ZZ, 3M-POS) for 3D printers and robotics.",
        "student_notes": "Competitive pricing on LM8UU & flanged bearings; sells in small qty.",
    },
    {
        "store_id": "super_transmission_bearings",
        "store_name": "Super Transmission Bearings",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Saddar",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923158603754",
        "contact_name": "Waleed Qasim Sheikh",
        "maps_url": "https://www.google.com/maps/search/Super+Transmission+Bearings+Saddar+Karachi",
        "specialty": "Linear bearings (LM8UU, LM12UU) and stainless steel smooth rods (8mm, 12mm).",
        "student_notes": "Carries 8mm & 12mm stainless rods in 3000mm lengths; cut-to-size available.",
    },
    {
        "store_id": "murtaza_fus_shershah",
        "store_name": "Murtaza FUS Bearings",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Shershah",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923212592398",
        "contact_name": "Murtaza FUS",
        "maps_url": "https://www.google.com/maps/search/Shershah+Bearing+Market+Karachi",
        "specialty": "Budget 623ZZ and general miniature bearings.",
        "student_notes": "Budget alternative for 623ZZ bearings (good below 80 mm/s speeds); cash only.",
    },
    {
        "store_id": "cheap_hardware_katchi_gali",
        "store_name": "Katchi Gali Fastener & Hardware Store",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Katchi Gali 3, Market Quarter",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923465577334",
        "contact_name": "",
        "maps_url": "https://www.google.com/maps/search/Katchi+Gali+3+Market+Quarter+Karachi",
        "specialty": "Bulk & student-qty metric Allen bolts (M3, M5 socket head screws) at wholesale Karachi rates.",
        "student_notes": "Cheapest M3/M5 socket bolts in Karachi (~Rs 3.4-4.1/pc in packs of 100-200).",
    },
    {
        "store_id": "hussaini_enterprises",
        "store_name": "Hussaini Enterprises",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Saddar / Market Quarter",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923052515253",
        "contact_name": "hussainienterprises1@gmail.com",
        "maps_url": "https://www.google.com/maps/search/Hussaini+Enterprises+Fasteners+Karachi",
        "specialty": "SS 304 grade Taiwan/Korea stainless steel M3, M4, M5 Allen screws, hex nuts, nyloc locknuts, and washers.",
        "student_notes": "High-grade SS 304 Taiwan/Korea fasteners; sells in packs of 30-100.",
    },
    {
        "store_id": "skms_and_sons",
        "store_name": "SKMS & Sons",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Denso Hall, North Napier Road",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923361422270",
        "contact_name": "Khurram",
        "maps_url": "https://www.google.com/maps/search/Denso+Hall+North+Napier+Road+Karachi",
        "specialty": "Industrial timing belts including Italian steel-wire 2MGT/GT2 6mm belts sold by the foot.",
        "student_notes": "Stocks genuine Italian steel-core 2MGT 6mm belt (~Rs 143/ft).",
    },
    {
        "store_id": "uni_metals_jail_road",
        "store_name": "Uni Metals",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Jail Road",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923002198339",
        "contact_name": "Rashid",
        "maps_url": "https://maps.app.goo.gl/nyQ4JLtz1RbHiatWA",
        "specialty": "Anodized 2020 T-Slot / V-Slot aluminium extrusions (T6, 3000mm lengths, sold per foot).",
        "student_notes": "Sold per foot (~Rs 280-340/ft); also linked with LuckyHome.pk extrusions.",
    },
    {
        "store_id": "hs_pneumatic_hub",
        "store_name": "H&S Pneumatic Hub",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Saddar / Plaza",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923348597997",
        "contact_name": "Umer Habib",
        "maps_url": "https://www.google.com/maps/search/Plaza+Market+Karachi",
        "specialty": "Pneumatic push-fit fittings (PC4-M6, PC4-M10) and PTFE tubing connectors.",
        "student_notes": "Sells single pieces (~Rs 100 for PC4-M6); call/WhatsApp before visiting.",
    },
    {
        "store_id": "nazeer_sanitary_electric",
        "store_name": "Nazeer Sanitary & Electric Store",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Azam Basti, DHA Phase 1",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923003398460",
        "contact_name": "",
        "maps_url": "https://www.google.com/maps/search/Azam+Basti+Defence+Phase+1+Karachi",
        "specialty": "Hand tools, hacksaws, electrical supplies, and general workshop hardware.",
        "student_notes": "Convenient near DHA Phase 1 for basic tools and wiring consumables.",
    },
    {
        "store_id": "3dprint_pk",
        "store_name": "3DPRINT.PK",
        "website_url": "https://3dprint.pk",
        "city": "Karachi",
        "market_area": "Block-15, Gulistan-e-Johar",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923323377468",
        "contact_name": "",
        "maps_url": "https://www.google.com/maps/search/Block+15+Gulistan-e-Johar+Karachi",
        "specialty": "3D printing filaments (XPLORER PLA+ 1.75mm), 3D printer spares, and local 3D printing services.",
        "student_notes": "Karachi pickup in Gulistan-e-Johar or local delivery; also offers 3D printing.",
    },
    {
        "store_id": "etech_retails",
        "store_name": "Etech Retails",
        "website_url": "https://etechretails.com",
        "city": "Karachi",
        "market_area": "Regal / Saddar",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+922135630392",
        "contact_name": "",
        "maps_url": "https://www.google.com/maps/search/Regal+Chowk+Saddar+Karachi",
        "specialty": "3D printer electronics & spares: RAMPS 1.6, DRV8825, 20x4 LCD, MK8 extruders, E3D V6 hotends.",
        "student_notes": "Stocks RAMPS, stepper drivers, and hotend assemblies in Karachi.",
    },
    {
        "store_id": "omega_primes_eng",
        "store_name": "Omega Primes Engineering",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Karachi (Direct / Call)",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923452413282",
        "contact_name": "Omer Siddique",
        "maps_url": "https://www.google.com/maps/search/Saddar+Electronics+Market+Karachi",
        "specialty": "NEMA 17 stepper motors and robotics motion parts.",
        "student_notes": "Good source for NEMA 17 steppers (~Rs 1,000); WhatsApp to confirm stock.",
    },
    {
        "store_id": "faizan_electronics_karachi",
        "store_name": "Faizan Electronics",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Hashoo / Cooperative Market, Saddar",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923343518650",
        "contact_name": "",
        "maps_url": "https://www.google.com/maps/search/Cooperative+Market+Saddar+Karachi",
        "specialty": "Switching power supplies (12V 30A/33A 400W SMPS / Jali wali supply) and power cables.",
        "student_notes": "Used/tested 12V 30A supplies can go as low as Rs 1,200—inspect output voltage before buying.",
    },
    {
        "store_id": "regal_electronics_market",
        "store_name": "Regal Electronics Market (Saddar)",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Regal Chowk, Saddar",
        "store_type": "Physical / Walk-in",
        "whatsapp": "",
        "contact_name": "",
        "maps_url": "https://www.google.com/maps/search/Regal+Electronics+Market+Karachi",
        "specialty": "Karachi's primary walk-in hub for wiring, silicone/AWG cables, JST/Relimate connectors, switches, fans, solder, flux, and basic electronics.",
        "student_notes": "Ask for parts using local Urdu/market names (Relimate, Jali wali supply, Tanka). Cash preferred; open Mon–Sat.",
    },
    {
        "store_id": "diy_automation_pk",
        "store_name": "DIY Automation",
        "website_url": "https://diyautomation.pk",
        "city": "Pakistan (Online)",
        "market_area": "Online PK",
        "store_type": "Online",
        "whatsapp": "",
        "contact_name": "",
        "maps_url": "",
        "specialty": "CNC & 3D printer mechanical parts: GT2 pulleys, flexible couplers, 2020 corner brackets, T8 lead screws, metric screws.",
        "student_notes": "Reliable online source for 3D printer & CNC motion hardware.",
    },
    {
        "store_id": "electrobes_pk",
        "store_name": "Electrobes",
        "website_url": "https://electrobes.com",
        "city": "Lahore (Ships Nationwide)",
        "market_area": "Online PK",
        "store_type": "Online",
        "whatsapp": "",
        "contact_name": "",
        "maps_url": "",
        "specialty": "T-nuts (M3/M5), robotics, Arduino, and maker electronics.",
        "student_notes": "Ships nationwide to Karachi.",
    },
    {
        "store_id": "electronation_pk",
        "store_name": "Electronation.pk",
        "website_url": "https://electronation.pk",
        "city": "Karachi (Online)",
        "market_area": "Online PK (Karachi)",
        "store_type": "Online",
        "whatsapp": "+923202523525",
        "contact_name": "",
        "maps_url": "",
        "specialty": "3D printer hotends (J-Head V6), Arduino/IoT boards, and sensors.",
        "student_notes": "Karachi-based online store with fast local delivery.",
    },
    {
        "store_id": "multan_electronics",
        "store_name": "Multan Electronics",
        "website_url": "https://multanelectronics.com",
        "city": "Multan (Ships Nationwide)",
        "market_area": "Online PK",
        "store_type": "Online",
        "whatsapp": "+923326772605",
        "contact_name": "",
        "maps_url": "",
        "specialty": "3D printer heated beds (MK2B), stepper motors, and electronics modules.",
        "student_notes": "Ships nationwide; WhatsApp responsive.",
    },
    {
        "store_id": "mereeco_electronics",
        "store_name": "MEREECO Electronics",
        "website_url": "https://mreeco.com",
        "city": "Pakistan (Online)",
        "market_area": "Online PK",
        "store_type": "Online",
        "whatsapp": "+923429472107",
        "contact_name": "",
        "maps_url": "",
        "specialty": "3D printer heated beds (MK2B 12V/24V) and electronics parts.",
        "student_notes": "Competitive MK2B heated bed pricing.",
    },
    {
        "store_id": "luckyhome_pk",
        "store_name": "LuckyHome.pk",
        "website_url": "https://luckyhome.pk",
        "city": "Karachi (Online & Pickup)",
        "market_area": "Jail Road, Karachi / Online PK",
        "store_type": "Online",
        "whatsapp": "+923002198339",
        "contact_name": "",
        "maps_url": "https://maps.app.goo.gl/nyQ4JLtz1RbHiatWA",
        "specialty": "Anodised 2020 T-Slot and V-Slot aluminium extrusions sold per foot.",
        "student_notes": "Same contact as Uni Metals Jail Road; order online or pick up in Karachi.",
    },
    {
        "store_id": "industryparts_pk",
        "store_name": "IndustryParts.pk",
        "website_url": "https://industryparts.pk",
        "city": "Pakistan (Online)",
        "market_area": "Online PK",
        "store_type": "Online",
        "whatsapp": "+923230453838",
        "contact_name": "",
        "maps_url": "",
        "specialty": "2020 T-Slot aluminium extrusions (2m lengths) for CNC and 3D printers.",
        "student_notes": "Ships 2-meter extrusion lengths nationwide.",
    },
    {
        "store_id": "laserengraverspvtltd",
        "store_name": "Laser Engravers Pvt Ltd (laserengraverspvtld)",
        "website_url": "https://lasersengraverspvtltd.pk/",
        "city": "Karachi",
        "market_area": "Korangi Industrial Area (Sec. 24)",
        "address": "Shop #10, Plot #4, St #1, Sec. 24, Korangi Industrial Area, Karachi",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+92312551094",
        "contact_name": "Tanver Saleem (Director)",
        "maps_url": "https://www.google.com/maps/search/Sector+24+Korangi+Industrial+Area+Karachi",
        "specialty": "Laser engraving, laser cutting, and CNC machining services in Korangi Industrial Area.",
        "student_notes": "Personally verified by Basil Saeed Bari - Jiddat3d. Director Tanver Saleem answers directly on WhatsApp/phone.",
        "verified": True,
    },
    {
        "store_id": "zakai_enterprises",
        "store_name": "Zakai Enterprises",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Cooperative Market, Saddar",
        "address": "Shop #172, Saddar, Cooperative Market, Karachi",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923462755709",
        "contact_name": "Sarim (0346-2755709) / Asim (0312-7986352)",
        "maps_url": "https://www.google.com/maps/search/Cooperative+Market+Saddar+Karachi",
        "specialty": "PCB etching supplies: copper clad boards (4x12 inch), ferric chloride etchant, and electronics prototyping materials.",
        "student_notes": "Personally verified by Basil Saeed Bari - Jiddat3d. Contacts: Sarim 0346-2755709, Asim 0312-7986352.",
        "verified": True,
    },
    {
        "store_id": "rizwan_electronics_ic_corner",
        "store_name": "Rizwan Electronics (IC Corner)",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Cooperative Market, Saddar",
        "address": "Shop No. 179, Co-operative Market, Saddar, Karachi",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923112528040",
        "contact_name": "M. Rizwan (Cell: 0300-2757240) / Muhammad Iqbal (Proprietor) / Tel: 021-35638940",
        "maps_url": "https://www.google.com/maps/search/Co-operative+Market+Saddar+Karachi",
        "specialty": "Deals in all kinds of ICs (and drop-in alternatives), transistors, and general electronics parts.",
        "student_notes": "Carries almost every type of IC or an equivalent alternative. WhatsApp: 0311-2528040 · Cell: 0300-2757240 · Tel: 021-35638940.",
        "verified": True,
        "added_by": "Muhammad Khan - Habib University",
    },
    {
        "store_id": "asian_tools_center",
        "store_name": "Asian Tools Center",
        "website_url": "https://www.asiantoolscenter.com/",
        "city": "Karachi",
        "market_area": "Cooperative Market (Basement), Saddar",
        "address": "Shop C5-C15, Basement, Saddar Co-operative Market, Karachi",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923353020632",
        "contact_name": "0335-3020632 / 0311-8358361",
        "maps_url": "https://www.google.com/maps/search/Asian+Tools+Center+Saddar+Co-operative+Market+Karachi",
        "specialty": "Fixed-price wholesaler for electronics, mobile repair, industrial & IT tools: soldering irons & stations, multimeters, precision electric screwdrivers (Jakemy), metal vernier calipers, tweezers, wire strippers, spanners, and cable ties.",
        "student_notes": "Fixed-price wholesaler in Saddar Co-op Market Basement—significantly cheaper than street retail. Keep your receipt (No return/exchange without bill). Online orders also available at asiantoolscenter.com.",
        "review_text": "Sold me the Jakemy JM-8196 electric precision screwdriver kit for only Rs 7,900 when the regular market price is Rs 9,800–10,200, because they operate as fixed-price wholesalers. Amazing place to buy soldering irons, calipers, tweezers, and workshop tools in Karachi.",
        "review_image": "/static/reviews/asian-tools-center-jm8196.jpg",
        "verified": True,
        "added_by": "Basil Saeed Bari - Jiddat3d",
    },
    {
        "store_id": "mospec_international",
        "store_name": "MOSPEC International",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Sarmad Road (Near Passport Office), Saddar",
        "address": "Shop #4, Arafat Centre, Al Sadat Hotel, Sarmad Road, Near Passport Office, Saddar, Karachi-74400, Pakistan",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923002146400",
        "contact_name": "Muhammad Younus Bandukda: 0300-2146400 | Muhammad Anas Bandukda: 0300-2498718 | Muhammad Obaid Aziz: 0322-2654154 | Tel: +92-21-35685919",
        "maps_url": "https://www.google.com/maps/search/Arafat+Centre+Sarmad+Road+Near+Passport+Office+Saddar+Karachi",
        "specialty": "ICs, transistors, SMD & DIP components, 2.50mm/2.54mm connectors (male/female housings + crimp pins), cables, heat shrink tubing, cable ties & cable accessories.",
        "student_notes": "Email: mospecintl@hotmail.com | WeChat: mospecinternational | Landline: 021-35685919 | Sells connectors and heat shrink tubing in small student quantities (Bill #2701, 2026-12-18).",
        "verified": True,
        "added_by": "Basil Saeed Bari - Jiddat3d",
    },
    {
        "store_id": "general_electronics_ssuet",
        "store_name": "General Electronics (GE)",
        "website_url": "https://www.fb.com/generalelectronics",
        "city": "Karachi",
        "market_area": "Gulshan-e-Iqbal (Adjacent SSUET)",
        "address": "Shop #18, Plot #B-16, Block-5, Sardar Ali Sabir Road, Adjacent Sir Syed University of Eng. & Tech., Gulshan-e-Iqbal, Karachi",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923003549837",
        "contact_name": "Cell: 0300-3549837 | Tel: 021-34832239 | Email: generalelectronics2002@gmail.com",
        "maps_url": "https://www.google.com/maps/search/General+Electronics+Sir+Syed+University+Gulshan-e-Iqbal+Karachi",
        "specialty": "Arduino boards, sensor modules, robotics parts, industrial electronics, 3D printer hardware (heated beds, linear bearing blocks, leadscrews, couplers), and PCB/soldering consumables (UV solder mask).",
        "student_notes": "Right next to SSUET in Gulshan-e-Iqbal Block-5—super convenient for Gulshan/University Road students who want to skip a trip to Saddar. Email: generalelectronics2002@gmail.com | Tel: 021-34832239 (Verified purchase 2026-12-24 19:05 PKT, Slip #45).",
        "verified": True,
        "added_by": "Basil Saeed Bari - Jiddat3d",
    },
    {
        "store_id": "saz_mobile_parts_tools",
        "store_name": "SAZ Mobile Parts & Tools",
        "website_url": "",
        "city": "Karachi",
        "market_area": "Star City Mall, Saddar",
        "address": "LB-87, Star City Mall, Saddar, Karachi",
        "store_type": "Physical / Walk-in",
        "whatsapp": "+923333429823",
        "contact_name": "0333-3429823 / 0345-3681162 / 0339-2005339",
        "maps_url": "https://www.google.com/maps/search/Star+City+Mall+Saddar+Karachi",
        "specialty": "Soldering stations (Mastergo T12 Pro), fine solder wire (0.4mm), mobile repair parts, and electronics workshop tools.",
        "student_notes": "Star City Mall, Saddar (LB-87). Phones: 0333-3429823 / 0345-3681162 / 0339-2005339. Claim policy: accepted within 2 months after sale. Verified purchase Invoice #015640 (2026-12-26 06:18 PM).",
        "verified": True,
        "added_by": "Basil Saeed Bari - Jiddat3d",
    },
]

# Normalized listings extracted from all sheets of MIN_Delta-Initial Costing.xlsx
# (Sheet1, Sheet2, Sheet3 Karachi local names, Sheet4, Sheet5, Sheet6, Sheet7, HyperCube, Sheet8)
RAW_LISTINGS = [
    # Bearings & Linear Motion (Sheet1, HyperCube, Sheet8)
    ("3M-POS", "3M-POS Rod End Bearing", "Rod End / Heim Joint Bearing", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "M3 Rod End", "M3 bore rod-end spherical bearing for Delta arms", 350, "Fixed", "ma_bearing_center", "", "Sells in small qty"),
    ("F695-2RS", "F695 Flanged Ball Bearing", "F695 Flange Bearing", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "5x13x4mm Flanged", "5mm ID flanged bearing for GT2 idlers", 120, "Fixed", "ma_bearing_center", "", "Sells in small qty"),
    ("F623ZZ", "F623ZZ Flanged Miniature Bearing", "F623ZZ Flange Bearing", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "3x10x4mm Flanged", "3mm ID flanged bearing for CoreXY/HyperCube idlers", 200, "Fixed", "ma_bearing_center", "", "Gul Plaza walk-in"),
    ("623ZZ", "623ZZ Miniature Ball Bearing", "623ZZ Bearing", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "3x10x4mm", "3mm ID miniature bearing", 45, "Fixed", "murtaza_fus_shershah", "", "Cheaper alternative; good for speeds below 80 mm/s"),
    ("LM8UU", "LM8UU 8mm Linear Ball Bearing", "LM8UU Linear Bearing", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "8x15x24mm", "8mm shaft linear motion bearing", 250, "Fixed", "ma_bearing_center", "", "Alternative low price at M.A Bearing Center"),
    ("LM8UU", "LM8UU 8mm Linear Ball Bearing", "LM8UU Linear Bearing", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "8x15x24mm", "8mm shaft linear motion bearing", 250, "Fixed", "super_transmission_bearings", "", "Saddar walk-in; quoted Rs 250-300"),
    ("LM12UU", "LM12UU 12mm Linear Ball Bearing", "LM12UU Linear Bearing", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "12x21x30mm", "12mm shaft linear motion bearing for Z-axis", 280, "Fixed", "super_transmission_bearings", "", "Saddar walk-in"),
    ("ROD-8MM-SS", "8mm Stainless Steel Smooth Round Rod (3000mm)", "8mm SS Smooth Rod / Shaft", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "8mm Dia", "Hardened/SS 8mm linear shaft (sold per mm or 3m bar)", 3000, "Fixed", "super_transmission_bearings", "", "3000mm full length Rs 3,000 (~Rs 1.17/mm)"),
    ("ROD-12MM-SS", "12mm Stainless Steel Smooth Round Rod (3000mm)", "12mm SS Smooth Rod / Shaft", "bearing_linear", "Bearing & Linear Motion", "Mechanical", "Mechanical", "12mm Dia", "12mm linear shaft for heavy Z-axis (3m bar)", 4000, "Fixed", "super_transmission_bearings", "", "3000mm full length Rs 4,000 (~Rs 1.8/mm)"),

    # Motors & Motion (Sheet1, Sheet2, Sheet3, HyperCube)
    ("NEMA17", "NEMA 17 Stepper Motor (1.8° 1.5–1.7A)", "NEMA 17 / Stepper Motor", "stepper_motor", "Motors & Motion", "Electromechanical", "Mechanical", "42x42mm (5mm shaft)", "1.8° step, 1.5–1.7A, 40–48mm body, 4-wire bipolar", 1000, "Fixed", "omega_primes_eng", "", "Also check Digilog, DIY Electronics, Multan Electronics"),
    ("NEMA17", "NEMA 17 Stepper Motor (1.8° 1.5–1.7A)", "NEMA 17 / Stepper Motor", "stepper_motor", "Motors & Motion", "Electromechanical", "Mechanical", "42x42mm (5mm shaft)", "1.8° step, 5mm shaft", 1000, "Fixed", "digilog_pk", "", "Quoted Rs 1,000/unit"),
    ("GT2-BELT-6MM", "GT2 / 2MGT Steel-Core Timing Belt (6mm)", "Timing Belt (6mm) / GT2 Belt", "motion_belt_pulley", "Motors & Motion", "Mechanical", "Mechanical", "2mm pitch, 6mm wide", "Italian steel-wire reinforced 2MGT 6mm belt (per foot)", 143, "Fixed", "skms_and_sons", "", "Denso Hall; Rs 1,000 for 7 ft (~Rs 143/ft)"),
    ("GT2-PULLEY-20T", "GT2 20T Aluminum Timing Pulley (5mm Bore, 6mm Belt)", "Belt Pulley (5mm bore) / GT2 Pulley", "motion_belt_pulley", "Motors & Motion", "Mechanical", "Mechanical", "20T, 5mm bore", "Fits NEMA 17 5mm shaft, 6mm GT2 belt", 210, "Fixed", "diy_automation_pk", "", "Black anodized aluminum"),
    ("COUPLER-5X8", "Flexible Shaft Coupler 5mm to 8mm (D19 L25)", "Flexible Coupler / Z-Motor Coupler", "motion_belt_pulley", "Motors & Motion", "Mechanical", "Mechanical", "5mm to 8mm bore", "Aluminum flexible coupling for NEMA 17 to T8 leadscrew", 250, "Fixed", "diy_automation_pk", "", "Silver aluminum"),
    ("T8-LEADSCREW-300", "T8 Lead Screw 300mm with Square Brass Nut", "T8 Lead Screw / Z-axis Screw (8mm)", "motion_belt_pulley", "Motors & Motion", "Mechanical", "Mechanical", "8mm dia, 300mm", "T8-8 300mm Z-axis leadscrew + nut", 580, "Fixed", "diy_automation_pk", "", "Includes square nut"),

    # Extrusions & Frame (Sheet6, HyperCube, Sheet8)
    ("EXT-2020-TSLOT", "2020 T-Slot Aluminium Extrusion (T6, per Foot)", "2020 Aluminium Extrusion / T-Slot", "extrusion_frame", "Extrusions & Frame", "Mechanical", "Mechanical", "20x20mm (per ft)", "Anodized T6 2020 extrusion, 3000mm full bars available", 280, "Fixed", "uni_metals_jail_road", "", "Jail Road Karachi; Rs 280-340/ft"),
    ("EXT-2020-VSLOT", "2020 V-Slot / T-Slot Anodized Aluminium Extrusion (1 ft)", "2020 V-Slot Extrusion", "extrusion_frame", "Extrusions & Frame", "Mechanical", "Mechanical", "20x20mm (per ft)", "TS-6 anodized 2020 V-slot profile", 290, "Fixed", "luckyhome_pk", "https://luckyhome.pk/products/lucky-extruded-aluminium-alloy-anodised-t-slot-v-slot?variant=41674730274864", "Per-foot pricing; Karachi pickup or delivery"),
    ("EXT-2020-2M", "2020 T-Slot Aluminium Extrusion (2 Meter)", "2020 T-Slot 2 Meter", "extrusion_frame", "Extrusions & Frame", "Mechanical", "Mechanical", "20x20mm (2m)", "2-meter CNC & 3D printer aluminium extrusion", 2200, "Fixed", "industryparts_pk", "https://industryparts.pk/products/aluminium-extrusion-for-cnc-and-3d-printer-in-pakistan?variant=41198766522508", "Sold in 2m lengths"),
    ("BRACKET-2020-L", "2020 Aluminium L-Corner Bracket", "L-Bracket / 2020 Corner Fitting", "extrusion_frame", "Extrusions & Frame", "Mechanical", "Mechanical", "20x20mm", "Silver aluminum corner bracket for modular framing", 35, "Fixed", "diy_automation_pk", "", "Standard 2020 frame bracket"),
    ("BRACKET-2020-3WAY", "2020 3-Way Corner Cube Connector", "3-Way Corner / 2020 Cube", "extrusion_frame", "Extrusions & Frame", "Mechanical", "Mechanical", "20x20mm 3-way", "3-way corner joint for cube frames (HyperCube)", 350, "Fixed", "diy_automation_pk", "", "Rigid 3-axis corner joint"),
    ("TNUT-M3-2020", "M3 T-Slot Nut for 2020 Extrusion", "M3 T-Nut / 2020 Slot Nut", "extrusion_frame", "Extrusions & Frame", "Mechanical", "Mechanical", "M3 (2020)", "Drop-in M3 T-nut for 2020 aluminum channel", 20, "Fixed", "electrobes_pk", "", "Ships nationwide"),
    ("TNUT-M5-2020", "M5 T-Slot Nut for 2020 Extrusion", "M5 T-Nut / 2020 Tee Nut", "extrusion_frame", "Extrusions & Frame", "Mechanical", "Mechanical", "M5 (2020)", "Drop-in M5 T-nut for 2020 aluminum channel", 20, "Fixed", "electrobes_pk", "", "Ships nationwide"),

    # Fasteners & Pneumatic Fittings (Sheet1, Sheet4, Sheet5, Sheet7, HyperCube)
    ("PC4-M6", "PC4-M6 Pneumatic Push-Fit Fitting (4mm PTFE)", "PTFE Connector M6 / Push-fit Fitting", "pneumatic_fitting", "Bearings & Hardware", "Mechanical", "Mechanical", "M6 thread, 4mm OD", "Push-fit Bowden extruder fitting for 4mm PTFE tube", 100, "Fixed", "hs_pneumatic_hub", "", "Sells single qty"),
    ("M3-SHCS-8MM", "M3 x 8mm Socket Head Allen Bolt", "M3 Allen Bolt / M3 Paich (8mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 x 8mm", "Metric M3 socket head cap screw", 3, "Fixed", "cheap_hardware_katchi_gali", "", "Rs 3.4/pc (Rs 340 per 100 pcs)"),
    ("M3-SHCS-8MM", "M3 x 8mm Socket Head Allen Bolt", "M3 Allen Bolt / M3 Paich (8mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 x 8mm", "Metric M3 socket head cap screw", 24, "Fixed", "circuit_pk", "", "Small qty retail"),
    ("M3-SHCS-10MM", "M3 x 10mm Socket Head Allen Bolt", "M3 Allen Bolt / M3 Paich (10mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 x 10mm", "Metric M3 socket head cap screw", 3, "Fixed", "cheap_hardware_katchi_gali", "", "Rs 3.4/pc (Rs 340 per 100 pcs)"),
    ("M3-SHCS-10MM", "M3 x 10mm Socket Head Allen Bolt", "M3 Allen Bolt / M3 Paich (10mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 x 10mm", "Metric M3 socket head cap screw", 7, "Fixed", "diy_automation_pk", "", "Online pack pricing"),
    ("M3-SHCS-12MM", "M3 x 12mm SS 304 Socket Head Allen Bolt", "M3 Allen Bolt / M3 Paich (12mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 x 12mm SS304", "SS 304 grade Taiwan/Korea socket head screw", 15, "Fixed", "hussaini_enterprises", "", "SS 304 grade; packs of 50-100"),
    ("M3-SHCS-20MM", "M3 x 20mm SS 304 Socket Head Allen Bolt", "M3 Allen Bolt / M3 Paich (20mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 x 20mm SS304", "SS 304 grade socket head screw", 20, "Fixed", "hussaini_enterprises", "", "SS 304 grade"),
    ("M3-SHCS-20MM", "M3 x 20mm Socket Head Allen Bolt", "M3 Allen Bolt / M3 Paich (20mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 x 20mm", "Metric M3 socket head screw", 11, "Fixed", "diy_automation_pk", "", "Online pack pricing"),
    ("M3-HEX-NUT", "M3 SS 304 Hex Nut", "M3 Nut / M3 Choti Maa", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 SS304", "Stainless steel M3 hex nut", 4, "Fixed", "hussaini_enterprises", "", "Rs 3.5/pc in bulk"),
    ("M3-NYLOC-NUT", "M3 SS 304 Nyloc Locknut", "M3 Locknut / Nyloc Nut", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M3 SS304", "Nylon-insert vibration-resistant locknut", 10, "Fixed", "hussaini_enterprises", "", "SS 304 grade"),
    ("M5-SHCS-8MM", "M5 x 8mm Socket Head Allen Bolt", "M5 Allen Bolt / M5 Paich (8mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M5 x 8mm", "For 2020 extrusion corner brackets", 4, "Fixed", "cheap_hardware_katchi_gali", "", "Rs 4/pc (Rs 800 per 200 pcs)"),
    ("M5-SHCS-8MM", "M5 x 8mm Socket/Button Head Bolt", "M5 Allen Bolt / M5 Paich (8mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M5 x 8mm", "For 2020 frame brackets", 11, "Fixed", "diy_automation_pk", "", "Online pack pricing"),
    ("M5-SHCS-8MM", "M5 x 8mm SS 304 Socket/Button Head Bolt", "M5 Allen Bolt / M5 Paich (8mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M5 x 8mm SS304", "SS 304 grade Taiwan/Korea", 20, "Fixed", "hussaini_enterprises", "", "SS 304 grade"),
    ("M5-SHCS-10MM", "M5 x 10mm Socket Head Allen Bolt", "M5 Allen Bolt / M5 Paich (10mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M5 x 10mm", "For 2020 extrusion corner brackets", 4, "Fixed", "cheap_hardware_katchi_gali", "", "Rs 4.1/pc (Rs 820 per 200 pcs)"),
    ("M5-SHCS-10MM", "M5 x 10mm Socket/Button Head Bolt", "M5 Allen Bolt / M5 Paich (10mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M5 x 10mm", "For 2020 frame brackets", 11, "Fixed", "diy_automation_pk", "", "Online pack pricing"),
    ("M5-SHCS-10MM", "M5 x 10mm SS 304 Socket/Button Head Bolt", "M5 Allen Bolt / M5 Paich (10mm)", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M5 x 10mm SS304", "SS 304 grade Taiwan/Korea", 22, "Fixed", "hussaini_enterprises", "", "SS 304 grade"),
    ("M5-HEX-NUT", "M5 SS 304 Hex Nut", "M5 Nut", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M5 SS304", "Stainless steel M5 hex nut", 6, "Fixed", "hussaini_enterprises", "", "Rs 5.5/pc in bulk"),
    ("M5-WASHER", "M5 SS 304 Plain Flat Washer", "M5 Washer / M5 Paakhar", "fastener_hardware", "Bearings & Hardware", "Mechanical", "Mechanical", "M5 SS304", "Stainless steel M5 flat washer", 3, "Fixed", "hussaini_enterprises", "", "SS 304 grade"),

    # 3D Printing, Toolhead & Electronics (Sheet1, Sheet2, Sheet3, Sheet6, HyperCube)
    ("RAMPS-1.6", "RAMPS 1.6 3D Printer Controller Shield", "RAMPS Board / 3D Printer Shield", "electronics_3d_printer", "Electronics & ICs", "Module / Dev Board", "Module / Board", "Arduino Mega Shield", "Upgraded MOSFETs over RAMPS 1.4; fits Arduino Mega 2560", 1200, "Fixed", "etech_retails", "", "Inspect solder joints & straight pins"),
    ("DRV8825-MOD", "DRV8825 Stepper Driver Module with Heatsink", "DRV8825 / Stepper Driver (Purple Board)", "motor_driver_module", "Motors & Motion", "Module / Dev Board", "Module / Board", "StepStick Module", "1/32 microstepping, higher current than A4988; set Vref", 280, "Fixed", "etech_retails", "", "Requires heatsink"),
    ("LCD-2004-SD", "2004 LCD Controller with SD Card Slot (RAMPS)", "20x4 LCD / 3D Printer Screen", "electronics_3d_printer", "Electronics & ICs", "Module / Dev Board", "Module / Board", "20x4 Character LCD", "Includes SD card slot and rotary encoder for RAMPS", 1600, "Fixed", "etech_retails", "", "Karachi stock"),
    ("LCD-2004-SD", "2004 LCD Controller with SD Card Slot (RAMPS)", "20x4 LCD / 3D Printer Screen", "electronics_3d_printer", "Electronics & ICs", "Module / Dev Board", "Module / Board", "20x4 Character LCD", "Includes SD card slot for RAMPS 1.4/1.6", 1700, "Fixed", "digilog_pk", "https://digilog.pk/products/ramps1-4-3d-printer-lcd-controller-with-sd-card-slot", "Direct product link"),
    ("MK8-EXTRUDER", "MK8 Aluminum Extruder Feed Kit", "MK8 Extruder Assembly", "hotend_extruder", "3D Printing & Toolhead", "Mechanical", "Mechanical", "1.75mm Filament", "All-metal MK8 drive gear extruder kit", 680, "Fixed", "etech_retails", "", "Check if drive gear & spring are included"),
    ("HOTEND-E3D-V6", "E3D V6 / J-Head Hotend Assembly (12V, 0.4mm)", "V6 Hotend / Garam Karne wala Part", "hotend_extruder", "3D Printing & Toolhead", "Mechanical", "Mechanical", "12V, 0.4mm Nozzle", "12V J-Head V6 hotend with heater cartridge & thermistor", 1450, "Fixed", "etech_retails", "", "Confirm 12V (not 24V) for RAMPS"),
    ("HOTEND-E3D-V6", "E3D V6 / J-Head Hotend Assembly (12V)", "V6 Hotend / Garam Karne wala Part", "hotend_extruder", "3D Printing & Toolhead", "Mechanical", "Mechanical", "12V, 1.75mm", "J-Head V6 hotend for 3D printer", 1699, "Fixed", "electronation_pk", "https://electronation.pk/shop/arduino-iot-boards/sensors/others/hot-end-for-3d-printer/", "Karachi online store"),
    ("HEATED-BED-MK2B", "MK2B 3D Printer PCB Heated Bed (214x214mm, 12V/24V)", "Heated Bed / Garam Bed (12V)", "filament_bed", "3D Printing & Toolhead", "Module / Dev Board", "Module / Board", "214x214mm PCB", "Dual-voltage 12V/24V heated bed; pair with external MOSFET", 1800, "Fixed", "mereeco_electronics", "https://mreeco.com/products/3d-printer-pcb-heated-bed-mk2b-12v-and-24v-in-pakistan-637736401937806934", "Best online price"),
    ("HEATED-BED-MK2B", "MK2B 3D Printer PCB Heated Bed (214x214mm, 12V/24V)", "Heated Bed / Garam Bed (12V)", "filament_bed", "3D Printing & Toolhead", "Module / Dev Board", "Module / Board", "214x214mm PCB", "Dual-voltage 12V/24V MK2B heated bed", 1950, "Fixed", "multan_electronics", "https://multanelectronics.com/shop/3d-printer-pcb-heated-bed-mk2b-12v-and-24v-in-pakistan/", "Ships nationwide"),
    ("PLA-PLUS-1KG", "XPLORER PLA+ 3D Printing Filament (1.75mm, 1kg)", "PLA+ Filament 1kg", "filament_bed", "3D Printing & Toolhead", "Consumable", "Mechanical", "1.75mm, 1kg Spool", "High-strength PLA+ filament spool", 6000, "Fixed", "3dprint_pk", "", "Gulistan-e-Johar Karachi pickup"),

    # Power, Wiring & Tools (Sheet2, Sheet3, HyperCube)
    ("SMPS-12V-30A", "12V 30A–33A (360W–400W) Switching Power Supply", "SMPS / Jali wali Supply / 12V 30A Bijli ka Box", "power_supply", "Wiring & Power", "Module / Dev Board", "Module / Board", "12V DC, 30–33A", "Enclosed switching PSU for 3D printers & LED strips", 3000, "Starting From", "faizan_electronics_karachi", "", "Used units as low as Rs 1,200—inspect output voltage before buying"),
    ("WIRE-14AWG-SILICONE", "14 AWG Silicone Copper Power Wire (Red/Black)", "14 Number Silicon Taar (Laal / Kaala)", "wiring_connector", "Wiring & Power", "Consumable", "Mechanical", "14 AWG (15A+)", "Heat-resistant flexible silicone wire for PSU & heated bed", None, "POR", "regal_electronics_market", "", "Available by the meter at Regal Electronics Market, Saddar"),
    ("CONN-JST-XH", "JST-XH / Relimate 2.54mm Connector Kit (2/3/4-Pin)", "Relimate Connector (White, 2.54mm)", "wiring_connector", "Wiring & Power", "Mechanical", "Through-Hole", "2.54mm Pitch", "2/3/4-pin housings & crimp pins for motors, fans, sensors", None, "POR", "regal_electronics_market", "", "Ask for 'Relimate Connector' at Regal Market; cash only"),
    ("CONN-DUPONT-254", "Dupont 2.54mm Jumper Housing & Crimp Pin Kit", "Jumper Headers (Black, 2.54mm) / Relimate Black", "wiring_connector", "Wiring & Power", "Mechanical", "Through-Hole", "2.54mm Pitch", "1x2, 1x3, 1x4 female housings + metal crimp pins", None, "POR", "regal_electronics_market", "", "Buy bags of 50-100 female crimp pins at Regal Market"),
    ("FAN-5015-12V", "5015 12V Radial Blower Fan", "Blower Fan 50mm / Turbine Fan (12V)", "cooling_fan", "3D Printing & Toolhead", "Electromechanical", "Mechanical", "50x50x15mm, 12V", "Radial blower fan for Hero Me Gen 7 part cooling", None, "POR", "regal_electronics_market", "", "Specify radial/blower (not axial) and 12V DC"),
    ("TOOL-HACKSAW", "Metal Frame Hacksaw", "Aari / Hacksaw", "workshop_tool", "PCB, Soldering & Tools", "Tool / Programmer", "Mechanical", "Hand Tool", "Standard hacksaw for cutting smooth rods & extrusions", 500, "Fixed", "nazeer_sanitary_electric", "", "Azam Basti / DHA Phase 1"),
    ("SOLDER-6040", "60/40 Rosin-Core Solder Wire (0.8mm) & Flux", "Solder / Tanka (0.8mm) & Flux Paste", "workshop_tool", "PCB, Soldering & Tools", "Consumable", "Mechanical", "0.8mm 60/40", "Standard electronics rosin-core tin-lead solder", None, "POR", "regal_electronics_market", "", "Readily available across Regal Market electronics stalls"),
    ("PCB-COPPER-CLAD-4X12", "Copper Clad PCB Board (4\" × 12\")", "Copper Clad / PCB Sheet (4x12 inch)", "workshop_tool", "PCB, Soldering & Tools", "Consumable", "Through-Hole", "4\" × 12\" Sheet", "Single/double-sided copper clad laminate for DIY PCB etching", 500, "Fixed", "zakai_enterprises", "", "Purchased at Shop #172, Cooperative Market, Saddar"),
    ("PCB-FERRIC-CHLORIDE", "Ferric Chloride PCB Etchant Bottle", "Ferric Chloride / PCB Etching Solution", "workshop_tool", "PCB, Soldering & Tools", "Consumable", "Chemical", "Bottle", "Ferric chloride solution for etching copper clad PCBs", 300, "Fixed", "zakai_enterprises", "", "Purchased at Shop #172, Cooperative Market, Saddar"),
    ("SVC-LASER-ENGRAVING-CNC", "Laser Engraving & Laser Cutting Service", "Laser Engraving / Laser Cutting (Korangi)", "fabrication_service", "Fabrication Services", "Service", "Service", "Custom Job", "Precision laser engraving and cutting for acrylic, metal, wood, and enclosures", None, "POR", "laserengraverspvtltd", "https://lasersengraverspvtltd.pk/", "Verified shop; ask for Director Tanver Saleem (+92312551094)"),
    ("SVC-CNC-MACHINING", "CNC Machining & Fabrication Service", "CNC Shop / CNC Cutting (Korangi)", "fabrication_service", "Fabrication Services", "Service", "Service", "Custom Job", "Custom CNC machining and industrial fabrication in Korangi Sector 24", None, "POR", "laserengraverspvtltd", "https://lasersengraverspvtltd.pk/", "Verified shop; ask for Director Tanver Saleem (+92312551094)"),
    ("IC-GENERAL-TRANSISTORS", "All Types of ICs, Transistors & Equivalents (Walk-in IC Counter)", "Har Qisam ki IC / Transistors / IC Alternatives", "microcontroller_ic", "Electronics & ICs", "IC / Discrete", "Mixed (DIP/SMD)", "DIP / SMD / TO-220", "Wide walk-in stock of logic, analog, power ICs, transistors, and drop-in alternatives", None, "POR", "rizwan_electronics_ic_corner", "", "Shop No. 179, Co-operative Market, Saddar; stocks almost any IC or equivalent alternative"),
    ("JAKEMY-JM-8196", "Jakemy JM-8196 Cordless Electric Precision Screwdriver Kit", "Electric Screwdriver Set / Jakemy JM-8196", "workshop_tool", "PCB, Soldering & Tools", "Tool / Programmer", "Mechanical", "4-Gear Electric Kit", "4-gear adjustable torque cordless precision screwdriver with magnetic bit set", 7900, "Fixed", "asian_tools_center", "https://www.asiantoolscenter.com/", "Fixed-price wholesale Rs 7,900 vs Rs 9,800-10,200 regular market price (Invoice #159844, 2026-12-05)"),
    ("YTH-VC92-CALIPER", "YTH VC92 Metal Vernier Caliper", "Metal Vernier Caliper / Vernier Gauge", "workshop_tool", "PCB, Soldering & Tools", "Tool / Programmer", "Mechanical", "Metal Vernier", "Durable metal vernier caliper for 3D printing & mechanical measurements", 3600, "Fixed", "asian_tools_center", "https://www.asiantoolscenter.com/", "Purchased at fixed wholesale rate (2026-12-05)"),
    ("SHEK-SK-341B-TWEEZER", "SHE-K SK-341B / TS-9803 Stainless Steel Electron Tweezer Set (3-in-1)", "SMD Tweezers / Chinti Set (Yellow Pack)", "workshop_tool", "PCB, Soldering & Tools", "Tool / Programmer", "Mechanical", "3-in-1 Stainless", "Stainless steel precision electronics tweezers (straight + curved)", 170, "Fixed", "asian_tools_center", "https://www.asiantoolscenter.com/", "Wholesale price Rs 170 (2026-12-05)"),
    ("RG45-WIRE-STRIPPER", "RG-45 Clipper & Wire Stripper (Yellow)", "Wire Stripper / Clipper", "workshop_tool", "PCB, Soldering & Tools", "Tool / Programmer", "Mechanical", "Hand Tool", "Compact yellow wire stripper and cutter for hookup/network cables", 70, "Fixed", "asian_tools_center", "https://www.asiantoolscenter.com/", "Wholesale price Rs 70 (2026-12-05)"),
    ("SHEK-SK67-SPANNER", "SHE-K SK 6/7 Ring-to-Ring Spanner", "6/7 Ring Spanner / Pana", "workshop_tool", "PCB, Soldering & Tools", "Tool / Programmer", "Mechanical", "6mm / 7mm Ring", "Small metric ring spanner for M3/M4 nuts and 3D printer nozzles", 140, "Fixed", "asian_tools_center", "https://www.asiantoolscenter.com/", "Wholesale price Rs 140 (2026-12-05)"),
    ("UM-CABLE-TIE-6IN", "UM Cable Tie 6\" (3.6mm) Pack", "Cable Tie / Zip Tie 6 inch", "fastener_hardware", "Bearings & Hardware", "Consumable", "Mechanical", "6 inch x 3.6mm", "Nylon cable ties for wiring harness management", 90, "Fixed", "asian_tools_center", "https://www.asiantoolscenter.com/", "Wholesale price Rs 90 (2026-12-05)"),
    ("UM-CABLE-TIE-8IN", "UM Cable Tie 8\" (3.6mm) Pack", "Cable Tie / Zip Tie 8 inch", "fastener_hardware", "Bearings & Hardware", "Consumable", "Mechanical", "8 inch x 3.6mm", "Longer nylon cable ties for frames and power bundles", 130, "Fixed", "asian_tools_center", "https://www.asiantoolscenter.com/", "Wholesale price Rs 130 (2026-12-05)"),
    ("SOLDER-IRONS-STATIONS", "Soldering Irons, Temperature-Controlled Stations & Multimeters", "Kaawiya / Soldering Iron / Soldering Station / Multimeter", "workshop_tool", "PCB, Soldering & Tools", "Tool / Programmer", "Mechanical", "Various Models", "Full wholesale range of standard & temp-controlled soldering irons, rework stations, and digital multimeters", None, "POR", "asian_tools_center", "https://www.asiantoolscenter.com/", "Fixed-price wholesaler in Saddar Co-op Market Basement; check asiantoolscenter.com for live models"),
    ("CONN-250-4PIN-F", "2.50mm 4-Pin Female Connector Housing + Crimp Pins", "2.50mm 4-Pin Female Connector / Relimate 4-Pin (with Pins)", "wiring_connector", "Wiring & Power", "Mechanical", "Through-Hole", "2.50mm 4-Pin Female", "4-pin female wire-to-board connector housing with crimp pins (MH/MG-250)", 20, "Fixed", "mospec_international", "", "Rs 20/pc (10 pcs = Rs 200, Bill #2701 on 2026-12-18)"),
    ("CONN-250-6PIN-F", "2.50mm 6-Pin Female Connector Housing + Crimp Pins", "2.50mm 6-Pin Female Connector / Relimate 6-Pin (with Pins)", "wiring_connector", "Wiring & Power", "Mechanical", "Through-Hole", "2.50mm 6-Pin Female", "6-pin female wire-to-board connector housing with crimp pins (MH/MG-250)", 50, "Fixed", "mospec_international", "", "Rs 50/pc (4 pcs = Rs 200, Bill #2701 on 2026-12-18)"),
    ("CONN-250-2PIN-M", "2.50mm 2-Pin Male Connector Header", "2.50mm 2-Pin Male Connector / Relimate 2-Pin Male", "wiring_connector", "Wiring & Power", "Mechanical", "Through-Hole", "2.50mm 2-Pin Male", "2-pin male connector (MH/MG-250)", 10, "Fixed", "mospec_international", "", "Rs 10/pc (2 pcs = Rs 20, Bill #2701 on 2026-12-18)"),
    ("HEATSHRINK-2MM", "Heat Shrink Tubing 2mm (per Meter)", "Heat Shrink 2mm / Garm Hone wali Nali (2mm)", "wiring_connector", "Wiring & Power", "Consumable", "Mechanical", "2mm Dia (1m)", "2mm diameter heat-shrinkable insulation sleeve sold per meter", 30, "Fixed", "mospec_international", "", "Rs 30/meter (Bill #2701 on 2026-12-18)"),
    ("HEATSHRINK-3MM", "Heat Shrink Tubing 3mm (per Meter)", "Heat Shrink 3mm / Garm Hone wali Nali (3mm)", "wiring_connector", "Wiring & Power", "Consumable", "Mechanical", "3mm Dia (1m)", "3mm diameter heat-shrinkable insulation sleeve sold per meter", 40, "Fixed", "mospec_international", "", "Rs 40/meter (Bill #2701 on 2026-12-18)"),
    ("HEATED-BED-MK2B", "3D Printer Heated Bed with Wiring Harness", "Heated Bed / Garam Bed (12V)", "filament_bed", "3D Printing & Toolhead", "Module / Dev Board", "Module / Board", "Heated Bed + Cable", "3D printer heated bed with pre-wired connector harness", 3000, "Fixed", "general_electronics_ssuet", "", "Purchased at General Electronics (Adjacent SSUET), Slip #45 on 2026-12-24 19:05 PKT"),
    ("SC8UU-BEARING-BLOCK", "SC8UU Aluminum Linear Bearing Pillow Block", "Bearing Block / Linear Slide Block", "bearing_linear", "Bearings & Hardware", "Mechanical", "Mechanical", "8mm Linear Block", "Aluminum linear motion bearing housing block for 8mm smooth rods", 400, "Fixed", "general_electronics_ssuet", "", "Purchased at General Electronics (Adjacent SSUET), Slip #45 on 2026-12-24 19:05 PKT"),
    ("T8-LEADSCREW-300", "T8 Threaded Lead Screw Rod", "Thread Rod / T8 Lead Screw", "motion_belt_pulley", "Motors & Motion", "Mechanical", "Mechanical", "8mm Lead Screw", "Threaded Z-axis leadscrew rod for 3D printers and CNC", 700, "Fixed", "general_electronics_ssuet", "", "Purchased at General Electronics (Adjacent SSUET), Slip #45 on 2026-12-24 19:05 PKT"),
    ("COUPLER-5X8", "Flexible Aluminum Shaft Coupling (5mm to 8mm)", "Flexible Coupling / Z-Motor Coupler", "motion_belt_pulley", "Motors & Motion", "Mechanical", "Mechanical", "5mm to 8mm bore", "Helical aluminum flexible shaft coupler for NEMA 17 to T8 leadscrew", 220, "Fixed", "general_electronics_ssuet", "", "Purchased at General Electronics (Adjacent SSUET), Slip #45 on 2026-12-24 19:05 PKT"),
    ("RL-UVH902G-SOLDER-MASK", "RELIFE RL-UVH902G UV Curable Solder Resist Mask (Green)", "UV Flux / UV Solder Mask (Green)", "workshop_tool", "PCB, Soldering & Tools", "Consumable", "Chemical", "Syringe (Green, 3s Fast Dry)", "3-second fast-dry UV curable green solder resist oil / PCB repair mask", 430, "Fixed", "general_electronics_ssuet", "", "Purchased at General Electronics (Adjacent SSUET), Slip #45 on 2026-12-24 19:05 PKT"),
    ("MGT12-PRO", "Mastergo T12 Pro (MGT12 Pro) Soldering Station", "T12 Soldering Station / Mastergo T12 Pro", "workshop_tool", "PCB, Soldering & Tools", "Tool / Programmer", "Mechanical", "200–240V AC, 120W, T12 Handle", "ESD-safe temperature-controlled T12 soldering station; 40–450°C, 120W peak, 4 tip slots, sponge tray", 7500, "Fixed", "saz_mobile_parts_tools", "", "Purchased at LB-87, Star City Mall, Saddar (Invoice #015640, 2026-12-26 06:18 PM). 2-month claim window."),
    ("MG-SOLDER-04", "Mastergo 0.4mm Solder Wire", "0.4mm Solder Wire / Fine Tanka Wire", "workshop_tool", "PCB, Soldering & Tools", "Consumable", "Mechanical", "0.4mm", "Fine 0.4mm solder wire (Mastergo brand)", 350, "Fixed", "saz_mobile_parts_tools", "", "Purchased at LB-87, Star City Mall, Saddar (Invoice #015640, 2026-12-26 06:18 PM)."),
]

# Enrich existing electronics part numbers with Karachi local market ask-for names
LOCAL_ALIAS_OVERRIDES = {
    "Arduino-Mega-2560": "Arduino Mega / Mega Board",
    "A4988": "A4988 / Stepper Driver (Red/Green Board)",
    "DRV8825": "DRV8825 / Stepper Driver (Purple Board)",
    "LM358": "LM358 Op-Amp IC",
    "LM393": "LM393 Comparator IC",
    "IRFZ44N": "IRFZ44N Power MOSFET",
    "ATmega328P": "ATmega328P / Arduino IC",
}


def slugify(text: str) -> str:
    s = re.sub(r"[^a-z0-9]+", "-", text.lower()).strip("-")
    return s or "item"


def main():
    stores_doc = json.loads((DATA_DIR / "stores.json").read_text(encoding="utf-8"))
    listings_doc = json.loads((DATA_DIR / "listings.json").read_text(encoding="utf-8"))

    stores_list = stores_doc["stores"] if isinstance(stores_doc, dict) else stores_doc
    listings_list = listings_doc["listings"] if isinstance(listings_doc, dict) else listings_doc

    # 1. Normalize & enrich existing stores
    stores_by_id = {}
    for st in stores_list:
        st.setdefault("market_area", "Saddar Electronics Market" if "Physical" in st.get("store_type", "") else "Online PK")
        st.setdefault("address", "")
        st.setdefault("whatsapp", "")
        st.setdefault("contact_name", "")
        st.setdefault("maps_url", "https://www.google.com/maps/search/Component+Centre+Saddar+Karachi" if st["store_id"] == "saddar_component_centre" else "")
        st.setdefault("student_notes", "Walk-in counter in Saddar; street pricing." if st["store_id"] == "saddar_component_centre" else "")
        st.setdefault("review_text", "")
        st.setdefault("review_image", "")
        st.setdefault("verified", False)
        st["added_by"] = st.get("added_by") or "Basil Saeed Bari - Jiddat3d"
        if st["store_id"] == "circuit_pk" and not st["whatsapp"]:
            st["whatsapp"] = "+923081379751"
        stores_by_id[st["store_id"]] = st

    # Add newly extracted Karachi & online stores (idempotent)
    for ns in NEW_STORES:
        sid = ns["store_id"]
        if sid in stores_by_id:
            for k, v in ns.items():
                if v and not stores_by_id[sid].get(k):
                    stores_by_id[sid][k] = v
            stores_by_id[sid].setdefault("address", "")
            stores_by_id[sid].setdefault("review_text", "")
            stores_by_id[sid].setdefault("review_image", "")
            stores_by_id[sid].setdefault("verified", False)
            stores_by_id[sid]["added_by"] = stores_by_id[sid].get("added_by") or "Basil Saeed Bari - Jiddat3d"
        else:
            ns_copy = dict(ns)
            ns_copy.setdefault("address", "")
            ns_copy.setdefault("review_text", "")
            ns_copy.setdefault("review_image", "")
            ns_copy.setdefault("verified", False)
            ns_copy.setdefault("added_by", "Basil Saeed Bari - Jiddat3d")
            ns_copy.setdefault("total_listings", 0)
            ns_copy.setdefault("in_stock_listings", 0)
            ns_copy.setdefault("direct_product_url_count", 0)
            stores_by_id[sid] = ns_copy

    # 2. Enrich existing listings with group_slug, group_label, local_market_name, added_by
    existing_keys = set()
    max_num = 0
    for r in listings_list:
        m = re.search(r"(\d+)$", r.get("id", ""))
        if m:
            max_num = max(max_num, int(m.group(1)))
        cat = r.get("category", "electronics")
        gslug, glabel = GROUP_MAP.get(cat, ("electronics", "Electronics & ICs"))
        r["group_slug"] = gslug
        r["group_label"] = glabel
        r.setdefault("local_market_name", LOCAL_ALIAS_OVERRIDES.get(r.get("part_number", ""), ""))
        r["added_by"] = r.get("added_by") or "Basil Saeed Bari - Jiddat3d"
        existing_keys.add((r.get("part_number", "").lower(), r.get("store_id", ""), r.get("price_pkr")))

    # 3. Append newly ingested listings from Raw_Data_Dumb (idempotent)
    added = 0
    for row in RAW_LISTINGS:
        (
            part_number,
            product_title,
            local_market_name,
            category,
            category_label,
            item_type,
            mounting_type,
            package,
            specs_summary,
            price_pkr,
            price_type,
            store_id,
            product_url,
            notes,
        ) = row
        dedup_key = (part_number.lower(), store_id, price_pkr)
        if dedup_key in existing_keys:
            continue
        max_num += 1
        st = stores_by_id[store_id]
        gslug, glabel = GROUP_MAP.get(category, ("electronics", "Electronics & ICs"))
        listings_list.append({
            "id": f"JDEX-{max_num:04d}",
            "source_id": "RAW-MIN-DELTA",
            "part_number": part_number,
            "product_title": product_title,
            "local_market_name": local_market_name,
            "category": category,
            "category_label": category_label,
            "group_slug": gslug,
            "group_label": glabel,
            "item_type": item_type,
            "mounting_type": mounting_type,
            "package": package,
            "specs_summary": specs_summary,
            "condition": "New",
            "price_pkr": price_pkr,
            "price_type": price_type,
            "in_stock": True,
            "store_id": store_id,
            "store_name": st["store_name"],
            "product_url": product_url,
            "store_url": st.get("website_url", ""),
            "url_type": "product" if product_url else "store_only",
            "notes": notes,
            "added_by": st.get("added_by") or "Basil Saeed Bari - Jiddat3d",
            "surveyed_date": TODAY,
        })
        existing_keys.add(dedup_key)
        added += 1

    # 4. Recompute store stats
    for st in stores_by_id.values():
        st["total_listings"] = 0
        st["in_stock_listings"] = 0
        st["direct_product_url_count"] = 0
    for r in listings_list:
        st = stores_by_id.get(r["store_id"])
        if st:
            st["total_listings"] += 1
            if r.get("in_stock"):
                st["in_stock_listings"] += 1
            if r.get("product_url"):
                st["direct_product_url_count"] += 1

    sorted_stores = sorted(
        stores_by_id.values(),
        key=lambda s: (0 if "Physical" in s.get("store_type", "") else 1, -s["total_listings"], s["store_name"]),
    )

    # 5. Rebuild parts_index.json
    grouped = defaultdict(list)
    for r in listings_list:
        if r.get("in_stock", True):
            grouped[(r["part_number"], r["item_type"])].append(r)

    parts_index = []
    for (pn, itype), offers in sorted(grouped.items(), key=lambda kv: (kv[0][0].lower(), kv[0][1])):
        first = offers[0]
        prices = [o["price_pkr"] for o in offers if isinstance(o.get("price_pkr"), (int, float))]
        local_names = sorted({o["local_market_name"] for o in offers if o.get("local_market_name")})
        parts_index.append({
            "slug": slugify(f"{pn}-{itype}" if itype not in ("Mechanical", "Consumable", "Electromechanical") else pn),
            "part_number": pn,
            "product_title": first["product_title"],
            "local_market_name": " / ".join(local_names),
            "category": first["category"],
            "category_label": first["category_label"],
            "group_slug": first["group_slug"],
            "group_label": first["group_label"],
            "item_type": itype,
            "mounting_type": first["mounting_type"],
            "package": first["package"],
            "specs_summary": first["specs_summary"],
            "min_price_pkr": min(prices) if prices else None,
            "max_price_pkr": max(prices) if prices else None,
            "offer_count": len(offers),
            "offers": [
                {
                    "id": o["id"],
                    "store_id": o["store_id"],
                    "store_name": o["store_name"],
                    "price_pkr": o["price_pkr"],
                    "price_type": o["price_type"],
                    "condition": o["condition"],
                    "product_url": o["product_url"],
                    "store_url": o["store_url"],
                    "notes": o["notes"],
                }
                for o in sorted(offers, key=lambda x: (x["price_pkr"] is None, x["price_pkr"] or 0))
            ],
        })

    # 6. Write JSON files
    stores_out = {
        "dataset": "JiddatDex Karachi & Pakistan Parts Sellers",
        "version": "1.1",
        "surveyed_date": TODAY,
        "store_count": len(sorted_stores),
        "stores": sorted_stores,
    }
    (DATA_DIR / "stores.json").write_text(json.dumps(stores_out, indent=2, ensure_ascii=False), encoding="utf-8")

    listings_out = {
        "dataset": "JiddatDex Normalized Listings",
        "version": "1.1",
        "surveyed_date": TODAY,
        "listing_count": len(listings_list),
        "listings": listings_list,
    }
    (DATA_DIR / "listings.json").write_text(json.dumps(listings_out, indent=2, ensure_ascii=False), encoding="utf-8")

    parts_out = {
        "dataset": "JiddatDex Parts Index",
        "version": "1.1",
        "surveyed_date": TODAY,
        "part_count": len(parts_index),
        "parts": parts_index,
    }
    (DATA_DIR / "parts_index.json").write_text(json.dumps(parts_out, indent=2, ensure_ascii=False), encoding="utf-8")

    # 7. Write CSVs
    if sorted_stores:
        store_fields = list(sorted_stores[0].keys())
        with (DATA_DIR / "stores.csv").open("w", newline="", encoding="utf-8") as f:
            w = csv.DictWriter(f, fieldnames=store_fields)
            w.writeheader()
            w.writerows(sorted_stores)

    if listings_list:
        listing_fields = list(listings_list[0].keys())
        with (DATA_DIR / "listings.csv").open("w", newline="", encoding="utf-8") as f:
            w = csv.DictWriter(f, fieldnames=listing_fields)
            w.writeheader()
            w.writerows(listings_list)

    part_csv_fields = ["slug", "part_number", "product_title", "local_market_name", "group_slug", "group_label", "category", "item_type", "mounting_type", "package", "min_price_pkr", "max_price_pkr", "offer_count"]
    with (DATA_DIR / "parts_index.csv").open("w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=part_csv_fields)
        w.writeheader()
        for p in parts_index:
            w.writerow({k: p.get(k, "") for k in part_csv_fields})

    print(f"Ingest complete: +{added} new listings -> {len(listings_list)} total listings, {len(parts_index)} parts, {len(sorted_stores)} stores")


if __name__ == "__main__":
    main()
