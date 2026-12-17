// Command e2e-fixture installs deterministic commerce fixtures in an isolated test database.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/config"
	"trendmerch-api/internal/database"
)

const (
	adminID    = "03000000-0000-0000-0000-000000000001"
	customerID = "03000000-0000-0000-0000-000000000002"
	categoryID = "03000000-0000-0000-0000-000000000003"
	productID  = "03000000-0000-0000-0000-000000000004"
	variantID  = "03000000-0000-0000-0000-000000000005"
	imageID    = "03000000-0000-0000-0000-000000000006"
	businessID = "03000000-0000-0000-0000-000000000007"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fatal(err)
	}
	marker := os.Getenv("REAL_E2E_ALLOW_DATABASE")
	if marker != cfg.Database.Name || !strings.HasPrefix(cfg.Database.Name, "trendmerch_e2e_") {
		fatal(fmt.Errorf("refusing database %q: explicit REAL_E2E_ALLOW_DATABASE marker and trendmerch_e2e_ prefix required", cfg.Database.Name))
	}
	db, err := database.New(cfg.Database)
	if err != nil {
		fatal(err)
	}
	defer db.Close()
	tx := db.DB().WithContext(context.Background()).Begin()
	if tx.Error != nil {
		fatal(tx.Error)
	}
	statements := []string{
		`INSERT INTO users(id,name,email,password_hash,role,status,auth_version) VALUES ('` + adminID + `','E2E Admin','e2e-admin@example.test','not-used','admin','active',1)`,
		`INSERT INTO admin_permissions(user_id,permission) VALUES ('` + adminID + `','catalog.manage'),('` + adminID + `','inventory.adjust'),('` + adminID + `','orders.manage'),('` + adminID + `','payments.manage')`,
		`INSERT INTO customers(id,name,phone_raw,phone_normalized,email,default_district,default_area,default_address) VALUES ('` + customerID + `','E2E Customer','01700000000','+8801700000000','e2e-customer@example.test','Dhaka','Dhanmondi','E2E Test Address')`,
		`INSERT INTO business_profiles(id,trading_name,address,phone,email) VALUES ('` + businessID + `','TrendMerch E2E','E2E Test Address','01700000000','e2e@example.test')`,
		`INSERT INTO categories(id,name,slug,status) VALUES ('` + categoryID + `','E2E Category','e2e-category','active')`,
		`INSERT INTO products(id,category_id,name,slug,base_price,status,selling_mode) VALUES ('` + productID + `','` + categoryID + `','E2E Ready Stock Tee','e2e-ready-stock-tee',1000,'active','ready_stock')`,
		`INSERT INTO product_variants(id,product_id,sku,combination_key,active,shipping_weight_grams) VALUES ('` + variantID + `','` + productID + `','E2E-TEE','default',true,200)`,
		`INSERT INTO product_images(id,product_id,object_key,url,alt_text,image_type,is_primary) VALUES ('` + imageID + `','` + productID + `','e2e/tee.jpg','/images/neon_rickshaw_tee.jpg','E2E tee','gallery',true)`,
		`INSERT INTO inventory_locations(id,code,name) VALUES ('00000000-0000-0000-0000-000000000001','MAIN','Main') ON CONFLICT DO NOTHING`,
		`INSERT INTO inventory_balances(variant_id,location_id,on_hand_quantity,reserved_quantity) VALUES ('` + variantID + `','00000000-0000-0000-0000-000000000001',20,0)`,
		`INSERT INTO inventory_movements(id,variant_id,location_id,quantity_delta,reason,source_type,actor_type,idempotency_key,resulting_on_hand_quantity) VALUES ('03000000-0000-0000-0000-000000000008','` + variantID + `','00000000-0000-0000-0000-000000000001',20,'initial_stock','e2e_fixture','system','e2e-initial-stock',20)`,
		`INSERT INTO manual_payment_methods(method,enabled,display_label,destination,instructions) VALUES ('bkash_manual',true,'bKash','01700000000','E2E only')`,
		// Start the admin browser test where production has allocated all units.
		`INSERT INTO orders(id,order_number,customer_name,customer_phone_raw,customer_phone_normalized,delivery_address,order_type,subtotal,delivery_charge,total,amount_due,payment_plan,order_status,delivery_status)
 VALUES ('03000000-0000-0000-0000-000000000009','TM-E2E-PRE','Preorder Buyer','01700000000','+8801700000000','Test address','preorder',55000,8000,63000,63000,'full_prepaid','ready_to_ship','ready_for_shipment')`,
		`INSERT INTO order_items(id,order_id,product_name_snapshot,unit_price,quantity,line_total,fulfillment_type,allocated_quantity)
 VALUES ('03000000-0000-0000-0000-000000000010','03000000-0000-0000-0000-000000000009','Preorder Tee',55000,1,55000,'preorder',1)`,
		`INSERT INTO deliveries(id,order_id,status) VALUES ('03000000-0000-0000-0000-000000000011','03000000-0000-0000-0000-000000000009','ready')`,
	}
	for _, statement := range statements {
		if err := tx.Exec(statement).Error; err != nil {
			tx.Rollback()
			fatal(err)
		}
	}
	if err := tx.Commit().Error; err != nil {
		fatal(err)
	}
	manager, err := auth.NewJWTManager(cfg.Auth.JWTSecret, time.Hour)
	if err != nil {
		fatal(err)
	}
	adminToken, err := manager.Generate(auth.Principal{UserID: adminID, Email: "e2e-admin@example.test", Role: "admin", Type: auth.PrincipalTypeAdmin, AuthVersion: 1})
	if err != nil {
		fatal(err)
	}
	customerToken, err := manager.Generate(auth.Principal{UserID: customerID, Phone: "+8801700000000", Type: auth.PrincipalTypeCustomer, AuthVersion: 1})
	if err != nil {
		fatal(err)
	}
	json.NewEncoder(os.Stdout).Encode(map[string]string{"admin_token": adminToken, "customer_token": customerToken, "product_slug": "e2e-ready-stock-tee", "variant_id": variantID})
}

func fatal(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
