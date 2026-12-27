package database_test

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"yatrio/backend/internal/database"
)

func TestParseGTFSDir(t *testing.T) {
	dir := t.TempDir()

	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	write("agency.txt", "agency_id,agency_name,agency_url,agency_timezone\nDIMTS,Delhi Integrated Multi-Modal Transit System Ltd.,https://www.dimts.in/,Asia/Kolkata\n")
	write("stops.txt", "stop_id,stop_code,stop_name,stop_lat,stop_lon\n1,9CE15308,Rohini Sec 22 Terminal,28.717971,77.063900\n2,49FEABBE,Lakhhi Ram Park,28.713533,77.060302\n4470,211FB561,Aman Vihar,28.711313,77.063228\n")
	write("routes.txt", "agency_id,route_id,route_long_name,route_short_name,route_desc,route_type\nDIMTS,1,102ADOWN,102ADOWN,Rohini Sec 22 Terminal to Azadpur Terminal,3\n")
	write("trips.txt", "route_id,service_id,trip_id,trip_headsign,trip_short_name,direction_id,block_id,shape_id,wheelchair_accessible,bikes_allowed\n1,1,1_FULL_06_05,Azadpur Terminal,,,,shp_3_1,0,0\n")
	write("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence,fare_stage,stop_dist\n1_FULL_06_05,06:05:00,06:05:00,1,0,0,\n1_FULL_06_05,06:07:00,06:07:00,2,1,0,\n1_FULL_06_05,06:35:00,06:35:00,4470,2,0,\n")
	write("shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence,shape_dist_traveled\nshp_3_1,28.717971,77.063900,1,0.0\nshp_3_1,28.711313,77.063228,2,800.0\n")

	ds, err := database.ParseGTFSDir(dir)
	if err != nil {
		t.Fatalf("ParseGTFSDir failed: %v", err)
	}
	if len(ds.Stops) != 3 {
		t.Fatalf("expected 3 stops, got %d", len(ds.Stops))
	}
	if len(ds.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(ds.Routes))
	}

	rt := ds.Routes[0]
	if rt.BusNumber != "102ADOWN" || rt.BoardingStopID != "1" || rt.DestinationStopID != "4470" {
		t.Fatalf("unexpected route metadata: %+v", rt)
	}
	if rt.DurationMinutes != 30 {
		t.Fatalf("expected 30 min duration, got %d", rt.DurationMinutes)
	}
	if len(rt.PolylinePoints) < 2 {
		t.Fatalf("expected polyline points from shapes.txt, got %d", len(rt.PolylinePoints))
	}
}

func TestParseGTFSZip(t *testing.T) {
	zipPath := filepath.Join(t.TempDir(), "staticData.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(zf)
	addFile := func(name, content string) {
		t.Helper()
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("create entry %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("write entry %s: %v", name, err)
		}
	}

	addFile("agency.txt", "agency_id,agency_name,agency_url,agency_timezone\nDIMTS,DIMTS,https://www.dimts.in/,Asia/Kolkata\n")
	addFile("stops.txt", "stop_id,stop_code,stop_name,stop_lat,stop_lon\n1,C1,Kashmere Gate,28.6675,77.2282\n2,C2,Red Fort,28.6562,77.2410\n")
	addFile("routes.txt", "agency_id,route_id,route_long_name,route_short_name,route_desc,route_type\nDIMTS,r1,102A,102A,Kashmere Gate to Red Fort,3\n")
	addFile("trips.txt", "route_id,service_id,trip_id,trip_headsign,direction_id,shape_id\nr1,s1,t1,Red Fort,0,\n")
	addFile("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence\nt1,07:00:00,07:00:00,1,1\nt1,07:15:00,07:15:00,2,2\n")
	addFile("shapes.txt", "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence\n")

	if err := zw.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	if err := zf.Close(); err != nil {
		t.Fatalf("close zip file: %v", err)
	}

	ds, err := database.ParseGTFSZip(zipPath)
	if err != nil {
		t.Fatalf("ParseGTFSZip failed: %v", err)
	}
	if len(ds.Stops) != 2 || len(ds.Routes) != 1 {
		t.Fatalf("unexpected zip dataset counts: stops=%d routes=%d", len(ds.Stops), len(ds.Routes))
	}
	if ds.Routes[0].DurationMinutes != 15 {
		t.Fatalf("expected 15 min duration, got %d", ds.Routes[0].DurationMinutes)
	}
}
