package database

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Delhi NCR geographic bounding box used to compute normalized (0..1) map_x / map_y.
const (
	delhiMinLat = 28.40
	delhiMaxLat = 28.90
	delhiMinLon = 76.80
	delhiMaxLon = 77.40
)

type gtfsStop struct {
	ID   string
	Code string
	Name string
	Lat  float64
	Lon  float64
}

type gtfsRoute struct {
	ID        string
	AgencyID  string
	ShortName string
	LongName  string
	Desc      string
}

type gtfsStopTime struct {
	Seq       int
	StopID    string
	Arrival   string
	Departure string
	DepSec    int
}

type gtfsShapePt struct {
	Seq int
	Lat float64
	Lon float64
}

// ParsedDataset holds all Delhi stops and routes constructed from a GTFS directory.
type ParsedDataset struct {
	Stops  []seedStop
	Routes []seedRoute
}

func normalizeDelhiPoint(lat, lon float64) (float64, float64) {
	x := (lon - delhiMinLon) / (delhiMaxLon - delhiMinLon)
	y := 1.0 - (lat-delhiMinLat)/(delhiMaxLat-delhiMinLat)
	if x < 0 {
		x = 0
	} else if x > 1 {
		x = 1
	}
	if y < 0 {
		y = 0
	} else if y > 1 {
		y = 1
	}
	return x, y
}

func parseGTFSSeconds(hhmmss string) int {
	parts := strings.Split(strings.TrimSpace(hhmmss), ":")
	if len(parts) != 3 {
		return -1
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	s, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return -1
	}
	return h*3600 + m*60 + s
}

func streamCSVReader(rc io.ReadCloser, name string, fn func(idx map[string]int, row []string) error) error {
	defer rc.Close()

	r := csv.NewReader(bufio.NewReaderSize(rc, 256*1024))
	r.ReuseRecord = true

	header, err := r.Read()
	if err != nil {
		return fmt.Errorf("read header %s: %w", name, err)
	}
	idx := make(map[string]int, len(header))
	for i, h := range header {
		idx[strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF"))] = i
	}

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read row %s: %w", name, err)
		}
		if err := fn(idx, rec); err != nil {
			return err
		}
	}
	return nil
}

func col(idx map[string]int, row []string, name string) string {
	i, ok := idx[name]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func colIndex(idx map[string]int, name string) int {
	if i, ok := idx[name]; ok {
		return i
	}
	return -1
}

func colAt(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

type gtfsOpener func(fileName string) (io.ReadCloser, error)

// ParseGTFSDir streams the GTFS files from dir and builds Delhi stops and routes.
func ParseGTFSDir(dir string) (*ParsedDataset, error) {
	return parseGTFSWithOpener(func(fileName string) (io.ReadCloser, error) {
		return os.Open(filepath.Join(dir, fileName))
	})
}

// ParseGTFSZip streams the GTFS files from a ZIP archive and builds Delhi stops and routes.
func ParseGTFSZip(zipPath string) (*ParsedDataset, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open gtfs zip %s: %w", zipPath, err)
	}
	defer zr.Close()

	byBase := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		byBase[filepath.Base(f.Name)] = f
	}

	return parseGTFSWithOpener(func(fileName string) (io.ReadCloser, error) {
		zf, ok := byBase[fileName]
		if !ok {
			return nil, fmt.Errorf("missing %s in zip archive", fileName)
		}
		return zf.Open()
	})
}

func parseGTFSWithOpener(openFile gtfsOpener) (*ParsedDataset, error) {
	readCSV := func(fileName string, fn func(idx map[string]int, row []string) error) error {
		rc, err := openFile(fileName)
		if err != nil {
			return err
		}
		return streamCSVReader(rc, fileName, fn)
	}

	agencies := map[string]string{}
	if err := readCSV("agency.txt", func(idx map[string]int, row []string) error {
		id := col(idx, row, "agency_id")
		name := col(idx, row, "agency_name")
		if id != "" {
			agencies[id] = name
		}
		return nil
	}); err != nil {
		return nil, err
	}

	stopsByID := map[string]gtfsStop{}
	var stops []seedStop
	if err := readCSV("stops.txt", func(idx map[string]int, row []string) error {
		id := col(idx, row, "stop_id")
		name := col(idx, row, "stop_name")
		lat, _ := strconv.ParseFloat(col(idx, row, "stop_lat"), 64)
		lon, _ := strconv.ParseFloat(col(idx, row, "stop_lon"), 64)
		if id == "" || name == "" {
			return nil
		}
		stopsByID[id] = gtfsStop{ID: id, Code: col(idx, row, "stop_code"), Name: name, Lat: lat, Lon: lon}
		mx, my := normalizeDelhiPoint(lat, lon)
		isLandmark := strings.Contains(strings.ToLower(name), "terminal") ||
			strings.Contains(strings.ToLower(name), "isbt") ||
			strings.Contains(strings.ToLower(name), "station")
		area := "Delhi NCR"
		if code := col(idx, row, "stop_code"); code != "" {
			area = "Stop Code " + code + ", Delhi NCR"
		}
		stops = append(stops, seedStop{
			ID:                 id,
			CityID:             "delhi",
			Name:               name,
			Area:               area,
			MapX:               mx,
			MapY:               my,
			Lat:                lat,
			Lng:                lon,
			DistanceFromUserKm: 0,
			IsLandmark:         isLandmark,
		})
		return nil
	}); err != nil {
		return nil, err
	}

	var gtfsRoutes []gtfsRoute
	if err := readCSV("routes.txt", func(idx map[string]int, row []string) error {
		id := col(idx, row, "route_id")
		if id == "" {
			return nil
		}
		shortName := col(idx, row, "route_short_name")
		longName := col(idx, row, "route_long_name")
		if shortName == "" {
			shortName = longName
		}
		gtfsRoutes = append(gtfsRoutes, gtfsRoute{
			ID:        id,
			AgencyID:  col(idx, row, "agency_id"),
			ShortName: shortName,
			LongName:  longName,
			Desc:      col(idx, row, "route_desc"),
		})
		return nil
	}); err != nil {
		return nil, err
	}

	// Map each route_id to a representative trip_id + shape_id, and trip_id -> route_id
	repTripForRoute := map[string]string{}
	repShapeForRoute := map[string]string{}
	tripToRoute := map[string]string{}
	usedShapes := map[string]bool{}
	repTrips := map[string]bool{}

	if err := readCSV("trips.txt", func(idx map[string]int, row []string) error {
		routeID := col(idx, row, "route_id")
		tripID := col(idx, row, "trip_id")
		shapeID := col(idx, row, "shape_id")
		if routeID == "" || tripID == "" {
			return nil
		}
		tripToRoute[tripID] = routeID
		if _, exists := repTripForRoute[routeID]; !exists {
			repTripForRoute[routeID] = tripID
			repTrips[tripID] = true
			if shapeID != "" {
				repShapeForRoute[routeID] = shapeID
				usedShapes[shapeID] = true
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// Stream stop_times.txt once: keep full stop sequence for repTrips, and first-stop departures per route.
	repTripStops := map[string][]gtfsStopTime{}
	routeDepartures := map[string]map[string]struct{}{}
	stTripCol, stSeqCol, stArrCol, stDepCol, stStopCol := -1, -1, -1, -1, -1
	stColsResolved := false

	if err := readCSV("stop_times.txt", func(idx map[string]int, row []string) error {
		if !stColsResolved {
			stTripCol = colIndex(idx, "trip_id")
			stSeqCol = colIndex(idx, "stop_sequence")
			stArrCol = colIndex(idx, "arrival_time")
			stDepCol = colIndex(idx, "departure_time")
			stStopCol = colIndex(idx, "stop_id")
			stColsResolved = true
		}
		tripID := colAt(row, stTripCol)
		routeID, ok := tripToRoute[tripID]
		if !ok {
			return nil
		}
		seq, err := strconv.Atoi(colAt(row, stSeqCol))
		if err != nil {
			return nil
		}
		arr := colAt(row, stArrCol)
		dep := colAt(row, stDepCol)
		if dep == "" {
			dep = arr
		}

		if seq <= 1 && dep != "" {
			if routeDepartures[routeID] == nil {
				routeDepartures[routeID] = map[string]struct{}{}
			}
			if len(routeDepartures[routeID]) < 12 {
				routeDepartures[routeID][dep] = struct{}{}
			}
		}

		if repTrips[tripID] {
			repTripStops[tripID] = append(repTripStops[tripID], gtfsStopTime{
				Seq:       seq,
				StopID:    colAt(row, stStopCol),
				Arrival:   arr,
				Departure: dep,
				DepSec:    parseGTFSSeconds(dep),
			})
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// Stream shapes.txt once for used shape_ids.
	shapePoints := map[string][]gtfsShapePt{}
	shIDCol, shSeqCol, shLatCol, shLonCol := -1, -1, -1, -1
	shColsResolved := false
	if err := readCSV("shapes.txt", func(idx map[string]int, row []string) error {
		if !shColsResolved {
			shIDCol = colIndex(idx, "shape_id")
			shSeqCol = colIndex(idx, "shape_pt_sequence")
			shLatCol = colIndex(idx, "shape_pt_lat")
			shLonCol = colIndex(idx, "shape_pt_lon")
			shColsResolved = true
		}
		shapeID := colAt(row, shIDCol)
		if !usedShapes[shapeID] {
			return nil
		}
		seq, err := strconv.Atoi(colAt(row, shSeqCol))
		if err != nil {
			return nil
		}
		lat, _ := strconv.ParseFloat(colAt(row, shLatCol), 64)
		lon, _ := strconv.ParseFloat(colAt(row, shLonCol), 64)
		shapePoints[shapeID] = append(shapePoints[shapeID], gtfsShapePt{Seq: seq, Lat: lat, Lon: lon})
		return nil
	}); err != nil {
		return nil, err
	}

	// Assemble seedRoutes
	routes := make([]seedRoute, 0, len(gtfsRoutes))
	for _, r := range gtfsRoutes {
		tripID := repTripForRoute[r.ID]
		stList := repTripStops[tripID]
		sort.Slice(stList, func(i, j int) bool { return stList[i].Seq < stList[j].Seq })

		allStopNames := make([]string, 0, len(stList))
		for _, st := range stList {
			if s, ok := stopsByID[st.StopID]; ok {
				allStopNames = append(allStopNames, s.Name)
			} else if st.StopID != "" {
				allStopNames = append(allStopNames, st.StopID)
			}
		}

		boardingID, boardingName := "", r.ShortName
		destID, destName := "", r.LongName
		if len(stList) > 0 {
			boardingID = stList[0].StopID
			if len(allStopNames) > 0 {
				boardingName = allStopNames[0]
			}
			destID = stList[len(stList)-1].StopID
			if len(allStopNames) > 0 {
				destName = allStopNames[len(allStopNames)-1]
			}
		}

		keyStops := pickKeyStops(allStopNames)

		durationMin := 30
		if len(stList) >= 2 {
			firstSec := stList[0].DepSec
			lastSec := stList[len(stList)-1].DepSec
			if firstSec >= 0 && lastSec > firstSec {
				durationMin = (lastSec - firstSec) / 60
				if durationMin < 1 {
					durationMin = 1
				}
			}
		}

		var deps []string
		for d := range routeDepartures[r.ID] {
			deps = append(deps, d)
		}
		sort.Strings(deps)

		opHours := "Scheduled GTFS"
		if len(deps) >= 2 {
			opHours = deps[0] + " – " + deps[len(deps)-1]
		} else if len(deps) == 1 {
			opHours = "First departure " + deps[0]
		}

		freqText := "Scheduled GTFS"
		if agName, ok := agencies[r.AgencyID]; ok && agName != "" {
			freqText = fmt.Sprintf("Scheduled (%s)", r.AgencyID)
		}

		poly := buildPolyline(shapePoints[repShapeForRoute[r.ID]], stList, stopsByID)

		routes = append(routes, seedRoute{
			ID:                  r.ID,
			CityID:              "delhi",
			BusNumber:           r.ShortName,
			DurationMinutes:     durationMin,
			BoardingStopID:      boardingID,
			BoardingStopName:    boardingName,
			DestinationStopID:   destID,
			DestinationStopName: destName,
			StopCount:           len(stList),
			WalkingDistanceKm:   0,
			KeyStopNames:        keyStops,
			AllStopNames:        allStopNames,
			PolylinePoints:      poly,
			SampleDepartures:    deps,
			FrequencyText:       freqText,
			OperatingHours:      opHours,
		})
	}

	return &ParsedDataset{Stops: stops, Routes: routes}, nil
}

func pickKeyStops(all []string) []string {
	if len(all) <= 4 {
		return append([]string(nil), all...)
	}
	return []string{
		all[0],
		all[len(all)/3],
		all[(2*len(all))/3],
		all[len(all)-1],
	}
}

func buildPolyline(pts []gtfsShapePt, stList []gtfsStopTime, stopsByID map[string]gtfsStop) []seedPoint {
	if len(pts) > 0 {
		sort.Slice(pts, func(i, j int) bool { return pts[i].Seq < pts[j].Seq })
		step := 1
		if len(pts) > 80 {
			step = len(pts) / 80
		}
		out := make([]seedPoint, 0, 82)
		for i := 0; i < len(pts); i += step {
			mx, my := normalizeDelhiPoint(pts[i].Lat, pts[i].Lon)
			out = append(out, seedPoint{X: mx, Y: my, Lat: f64Ptr(pts[i].Lat), Lng: f64Ptr(pts[i].Lon)})
		}
		last := pts[len(pts)-1]
		mx, my := normalizeDelhiPoint(last.Lat, last.Lon)
		out = append(out, seedPoint{X: mx, Y: my, Lat: f64Ptr(last.Lat), Lng: f64Ptr(last.Lon)})
		return out
	}

	out := make([]seedPoint, 0, len(stList))
	for _, st := range stList {
		if s, ok := stopsByID[st.StopID]; ok {
			mx, my := normalizeDelhiPoint(s.Lat, s.Lon)
			out = append(out, seedPoint{X: mx, Y: my, Lat: f64Ptr(s.Lat), Lng: f64Ptr(s.Lon)})
		}
	}
	return out
}

// ImportGTFSDirToPostgres parses staticData from dir and upserts all Delhi stops & routes into Cloud Postgres.
func ImportGTFSDirToPostgres(ctx context.Context, pool *pgxpool.Pool, dir string) (int, int, error) {
	ds, err := ParseGTFSDir(dir)
	if err != nil {
		return 0, 0, err
	}
	return upsertParsedDataset(ctx, pool, ds)
}

// ImportGTFSZipToPostgres parses staticData.zip and upserts all Delhi stops & routes into Cloud Postgres.
func ImportGTFSZipToPostgres(ctx context.Context, pool *pgxpool.Pool, zipPath string) (int, int, error) {
	ds, err := ParseGTFSZip(zipPath)
	if err != nil {
		return 0, 0, err
	}
	return upsertParsedDataset(ctx, pool, ds)
}

// EnsureTransitDataLoaded checks whether Delhi stops and routes are populated in PostgreSQL,
// and if empty, loads them from sourcePath (either a .zip archive or GTFS directory).
func EnsureTransitDataLoaded(ctx context.Context, pool *pgxpool.Pool, sourcePath string, logger *slog.Logger) {
	var stopCount, routeCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM bus_stops WHERE city_id = 'delhi'").Scan(&stopCount); err != nil {
		logger.Error("gtfs check bus_stops failed", "err", err)
		return
	}
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM bus_routes WHERE city_id = 'delhi'").Scan(&routeCount); err != nil {
		logger.Error("gtfs check bus_routes failed", "err", err)
		return
	}
	if stopCount > 0 && routeCount > 0 {
		logger.Info("delhi transit data already loaded", "stops", stopCount, "routes", routeCount)
		return
	}

	resolved := resolveGTFSSourcePath(sourcePath)
	if resolved == "" {
		logger.Warn("delhi transit tables are empty and no GTFS source was found", "configured_path", sourcePath)
		return
	}

	logger.Info("delhi transit tables empty; starting background GTFS import", "source", resolved)
	importCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	var stops, routes int
	var err error
	if strings.HasSuffix(strings.ToLower(resolved), ".zip") {
		stops, routes, err = ImportGTFSZipToPostgres(importCtx, pool, resolved)
	} else {
		stops, routes, err = ImportGTFSDirToPostgres(importCtx, pool, resolved)
	}
	if err != nil {
		logger.Error("background gtfs import failed", "source", resolved, "err", err)
		return
	}
	logger.Info("background gtfs import complete", "stops_upserted", stops, "routes_upserted", routes)
}

func resolveGTFSSourcePath(configured string) string {
	candidates := []string{
		strings.TrimSpace(configured),
		"/app/data/staticData.zip",
		"data/staticData.zip",
		"../tooling/gtfs/source/staticData.zip",
		"../data",
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

func upsertParsedDataset(ctx context.Context, pool *pgxpool.Pool, ds *ParsedDataset) (int, int, error) {

	if err := SeedTransitData(ctx, pool); err != nil {
		return 0, 0, err
	}

	const batchSize = 500
	for i := 0; i < len(ds.Stops); i += batchSize {
		end := i + batchSize
		if end > len(ds.Stops) {
			end = len(ds.Stops)
		}
		batch := &pgx.Batch{}
		for _, s := range ds.Stops[i:end] {
			batch.Queue(`
				INSERT INTO bus_stops (id, city_id, name, area, map_x, map_y, lat, lng, distance_from_user_km, is_landmark)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
				ON CONFLICT (id) DO UPDATE SET
					city_id = EXCLUDED.city_id,
					name = EXCLUDED.name,
					area = EXCLUDED.area,
					map_x = EXCLUDED.map_x,
					map_y = EXCLUDED.map_y,
					lat = EXCLUDED.lat,
					lng = EXCLUDED.lng,
					is_landmark = EXCLUDED.is_landmark
			`, s.ID, s.CityID, s.Name, s.Area, s.MapX, s.MapY, s.Lat, s.Lng, s.DistanceFromUserKm, s.IsLandmark)
		}
		if err := pool.SendBatch(ctx, batch).Close(); err != nil {
			return 0, 0, fmt.Errorf("upsert stops batch %d: %w", i, err)
		}
	}

	for i := 0; i < len(ds.Routes); i += batchSize {
		end := i + batchSize
		if end > len(ds.Routes) {
			end = len(ds.Routes)
		}
		batch := &pgx.Batch{}
		for _, r := range ds.Routes[i:end] {
			keyStopsJSON, _ := json.Marshal(r.KeyStopNames)
			allStopsJSON, _ := json.Marshal(r.AllStopNames)
			polylineJSON, _ := json.Marshal(r.PolylinePoints)
			departuresJSON, _ := json.Marshal(r.SampleDepartures)

			batch.Queue(`
				INSERT INTO bus_routes (
					id, city_id, bus_number, duration_minutes, boarding_stop_id, boarding_stop_name,
					destination_stop_id, destination_stop_name, stop_count, walking_distance_km,
					key_stop_names, all_stop_names, polyline_points, sample_departures,
					frequency_text, operating_hours
				) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
				ON CONFLICT (id) DO UPDATE SET
					city_id = EXCLUDED.city_id,
					bus_number = EXCLUDED.bus_number,
					duration_minutes = EXCLUDED.duration_minutes,
					boarding_stop_id = EXCLUDED.boarding_stop_id,
					boarding_stop_name = EXCLUDED.boarding_stop_name,
					destination_stop_id = EXCLUDED.destination_stop_id,
					destination_stop_name = EXCLUDED.destination_stop_name,
					stop_count = EXCLUDED.stop_count,
					key_stop_names = EXCLUDED.key_stop_names,
					all_stop_names = EXCLUDED.all_stop_names,
					polyline_points = EXCLUDED.polyline_points,
					sample_departures = EXCLUDED.sample_departures,
					frequency_text = EXCLUDED.frequency_text,
					operating_hours = EXCLUDED.operating_hours
			`, r.ID, r.CityID, r.BusNumber, r.DurationMinutes, r.BoardingStopID, r.BoardingStopName,
				r.DestinationStopID, r.DestinationStopName, r.StopCount, r.WalkingDistanceKm,
				keyStopsJSON, allStopsJSON, polylineJSON, departuresJSON, r.FrequencyText, r.OperatingHours)
		}
		if err := pool.SendBatch(ctx, batch).Close(); err != nil {
			return 0, 0, fmt.Errorf("upsert routes batch %d: %w", i, err)
		}
	}

	return len(ds.Stops), len(ds.Routes), nil
}
