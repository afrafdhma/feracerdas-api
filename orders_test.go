package main

import "testing"

func TestShipmentTransitions(t *testing.T) {
	db := testDatabase(t)
	h := application(db)
	_, err := db.Exec(`INSERT INTO warehouse(name,latitude,longitude) VALUES ('W',0,0);
 INSERT INTO customer(name,latitude,longitude) VALUES ('C',0,0);
 INSERT INTO vehicle(plate,warehouse_id,capacity_kg,capacity_m3) VALUES ('V',1,10,10);
 INSERT INTO product(name,sku,weight_kg,volume_m3) VALUES ('P','P',1,1);
 INSERT INTO stock VALUES (1,1,20);`)
	if err != nil {
		t.Fatal(err)
	}
	call(t, h, "POST", "/api/orders", `{"customer_id":1,"warehouse_id":1,"items":[{"product_id":1,"units":2}]}`, 201)
	call(t, h, "POST", "/api/shipments", `{"vehicle_id":1,"order_ids":[1]}`, 201)
	call(t, h, "PATCH", "/api/shipments/1", `{"status":"delivered"}`, 409)
	call(t, h, "PATCH", "/api/shipments/1", `{"status":"dispatched"}`, 204)
	call(t, h, "PATCH", "/api/shipments/1", `{"status":"delivered"}`, 204)
	call(t, h, "PATCH", "/api/shipments/1", `{"status":"dispatched"}`, 409)
	var status string
	if err := db.QueryRow("SELECT status FROM orders WHERE id=1").Scan(&status); err != nil || status != "delivered" {
		t.Fatal(status, err)
	}
}
