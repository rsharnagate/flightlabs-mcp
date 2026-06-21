package main

import (
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	client, err := NewClient()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	s := server.NewMCPServer(
		"flightlabs",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	// Real-time flights
	s.AddTool(mcp.NewTool("real_time_flights",
		mcp.WithDescription("Get real-time (live) flight data. Filter by route, airline, flight number, registration, or hex."),
		mcp.WithString("depIata", mcp.Description("Departure airport IATA code")),
		mcp.WithString("arrIata", mcp.Description("Arrival airport IATA code")),
		mcp.WithString("depIcao", mcp.Description("Departure airport ICAO code")),
		mcp.WithString("arrIcao", mcp.Description("Arrival airport ICAO code")),
		mcp.WithString("airlineIata", mcp.Description("Airline IATA code")),
		mcp.WithString("airlineIcao", mcp.Description("Airline ICAO code")),
		mcp.WithString("flightIata", mcp.Description("Flight IATA number (e.g. AA123)")),
		mcp.WithString("flightIcao", mcp.Description("Flight ICAO number")),
		mcp.WithString("flightNum", mcp.Description("Flight number without airline prefix")),
		mcp.WithString("regNum", mcp.Description("Aircraft registration number")),
		mcp.WithString("hex", mcp.Description("Aircraft ICAO24 hex code")),
		mcp.WithString("flag", mcp.Description("Aircraft country flag (ISO 2-letter)")),
		mcp.WithString("limit", mcp.Description("Max results")),
	), handleRealTimeFlights(client))

	// Flights with callsign
	s.AddTool(mcp.NewTool("flights_with_callsign",
		mcp.WithDescription("Get flight data by ATC callsign."),
		mcp.WithString("callsign", mcp.Description("ATC callsign"), mcp.Required()),
	), handleFlightsWithCallsign(client))

	// Historical flights
	s.AddTool(mcp.NewTool("historical_flights",
		mcp.WithDescription("Get historical flight data for a specific date."),
		mcp.WithString("flight_date", mcp.Description("Date (YYYY-MM-DD)"), mcp.Required()),
		mcp.WithString("dep_iata", mcp.Description("Departure airport IATA code")),
		mcp.WithString("arr_iata", mcp.Description("Arrival airport IATA code")),
		mcp.WithString("airline_iata", mcp.Description("Airline IATA code")),
		mcp.WithString("flight_iata", mcp.Description("Flight IATA number")),
		mcp.WithString("flight_number", mcp.Description("Flight number")),
		mcp.WithString("limit", mcp.Description("Max results")),
		mcp.WithString("offset", mcp.Description("Pagination offset")),
	), handleHistoricalFlights(client))

	// Flight schedules
	s.AddTool(mcp.NewTool("flight_schedules",
		mcp.WithDescription("Get departure or arrival schedules for an airport."),
		mcp.WithString("iataCode", mcp.Description("Airport IATA code"), mcp.Required()),
		mcp.WithString("type", mcp.Description("departure or arrival"), mcp.Required()),
	), handleFlightSchedules(client))

	// Future flights
	s.AddTool(mcp.NewTool("future_flights",
		mcp.WithDescription("Get scheduled future flights for an airport on a specific date."),
		mcp.WithString("iataCode", mcp.Description("Airport IATA code"), mcp.Required()),
		mcp.WithString("type", mcp.Description("departure or arrival"), mcp.Required()),
		mcp.WithString("date", mcp.Description("Date (YYYY-MM-DD)"), mcp.Required()),
	), handleFutureFlights(client))

	// Flight delay
	s.AddTool(mcp.NewTool("flight_delay",
		mcp.WithDescription("Get delayed flights for an airport filtered by minimum delay minutes."),
		mcp.WithString("iataCode", mcp.Description("Airport IATA code"), mcp.Required()),
		mcp.WithString("type", mcp.Description("departure or arrival"), mcp.Required()),
		mcp.WithString("delay", mcp.Description("Minimum delay in minutes (e.g. 30)")),
		mcp.WithString("airline_iata", mcp.Description("Filter by airline IATA code")),
	), handleFlightDelay(client))

	// Flights by airline
	s.AddTool(mcp.NewTool("flights_by_airline",
		mcp.WithDescription("Get all active flights operated by a specific airline."),
		mcp.WithString("airlineIata", mcp.Description("Airline IATA code")),
		mcp.WithString("airlineIcao", mcp.Description("Airline ICAO code")),
		mcp.WithString("limit", mcp.Description("Max results")),
	), handleFlightsByAirline(client))

	// Flight data by date
	s.AddTool(mcp.NewTool("flight_data_by_date",
		mcp.WithDescription("Get flight data filtered by route/airline/number."),
		mcp.WithString("depIata", mcp.Description("Departure airport IATA code")),
		mcp.WithString("arrIata", mcp.Description("Arrival airport IATA code")),
		mcp.WithString("airlineIata", mcp.Description("Airline IATA code")),
		mcp.WithString("flightNum", mcp.Description("Flight number")),
		mcp.WithString("limit", mcp.Description("Max results")),
	), handleFlightDataByDate(client))

	// Flight info by flight number
	s.AddTool(mcp.NewTool("flight_info_by_number",
		mcp.WithDescription("Get detailed flight info by IATA/ICAO flight number."),
		mcp.WithString("flightIata", mcp.Description("Flight IATA number (e.g. AA100)")),
		mcp.WithString("flightIcao", mcp.Description("Flight ICAO number")),
		mcp.WithString("flightNum", mcp.Description("Numeric flight number")),
		mcp.WithString("airlineIata", mcp.Description("Airline IATA code")),
	), handleFlightInfoByNumber(client))

	// Flight prices
	s.AddTool(mcp.NewTool("flight_prices",
		mcp.WithDescription("Get flight price estimates between two airports."),
		mcp.WithString("origin", mcp.Description("Origin airport IATA code"), mcp.Required()),
		mcp.WithString("destination", mcp.Description("Destination airport IATA code"), mcp.Required()),
		mcp.WithString("date", mcp.Description("Departure date (YYYY-MM-DD)"), mcp.Required()),
		mcp.WithString("adults", mcp.Description("Number of adult passengers")),
		mcp.WithString("currency", mcp.Description("Currency code (e.g. USD)")),
	), handleFlightPrices(client))

	// Airports by filter
	s.AddTool(mcp.NewTool("airports_by_filter",
		mcp.WithDescription("Search airports by IATA/ICAO code, country, city, or name."),
		mcp.WithString("iataCode", mcp.Description("Airport IATA code")),
		mcp.WithString("icaoCode", mcp.Description("Airport ICAO code")),
		mcp.WithString("countryCode", mcp.Description("Country ISO 2-letter code")),
		mcp.WithString("cityIataCode", mcp.Description("City IATA code")),
		mcp.WithString("nameContains", mcp.Description("Partial airport name")),
		mcp.WithString("limit", mcp.Description("Max results")),
		mcp.WithString("offset", mcp.Description("Pagination offset")),
	), handleAirportsByFilter(client))

	// Retrieve countries
	s.AddTool(mcp.NewTool("retrieve_countries",
		mcp.WithDescription("List all countries in the FlightLabs database."),
		mcp.WithString("limit", mcp.Description("Max results")),
		mcp.WithString("offset", mcp.Description("Pagination offset")),
	), handleRetrieveCountries(client))

	// Countries by code
	s.AddTool(mcp.NewTool("countries_by_code",
		mcp.WithDescription("Get country info by ISO 2-letter code."),
		mcp.WithString("code", mcp.Description("ISO 2-letter country code (e.g. US)"), mcp.Required()),
	), handleCountriesByCode(client))

	// Cities by IATA
	s.AddTool(mcp.NewTool("cities_by_iata",
		mcp.WithDescription("Get city info by IATA code or country code."),
		mcp.WithString("iataCode", mcp.Description("City IATA code")),
		mcp.WithString("countryCode", mcp.Description("Country ISO 2-letter code")),
		mcp.WithString("limit", mcp.Description("Max results")),
		mcp.WithString("offset", mcp.Description("Pagination offset")),
	), handleCitiesByIata(client))

	// Retrieve airlines
	s.AddTool(mcp.NewTool("retrieve_airlines",
		mcp.WithDescription("Search airlines by IATA/ICAO code, name, or country."),
		mcp.WithString("iata_code", mcp.Description("Airline IATA code")),
		mcp.WithString("icao_code", mcp.Description("Airline ICAO code")),
		mcp.WithString("airline_name", mcp.Description("Airline name or partial name")),
		mcp.WithString("country_code", mcp.Description("Country ISO 2-letter code")),
		mcp.WithString("limit", mcp.Description("Max results")),
		mcp.WithString("offset", mcp.Description("Pagination offset")),
	), handleRetrieveAirlines(client))

	// Airline routes
	s.AddTool(mcp.NewTool("airline_routes",
		mcp.WithDescription("Get routes operated by an airline or between airports."),
		mcp.WithString("airline_iata", mcp.Description("Airline IATA code")),
		mcp.WithString("airline_icao", mcp.Description("Airline ICAO code")),
		mcp.WithString("dep_iata", mcp.Description("Departure airport IATA code")),
		mcp.WithString("arr_iata", mcp.Description("Arrival airport IATA code")),
		mcp.WithString("limit", mcp.Description("Max results")),
		mcp.WithString("offset", mcp.Description("Pagination offset")),
	), handleAirlineRoutes(client))

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintln(os.Stderr, "server error:", err)
		os.Exit(1)
	}
}
