package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func resultToText(result map[string]interface{}) ([]mcp.Content, error) {
	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, err
	}
	return []mcp.Content{mcp.NewTextContent(string(b))}, nil
}

func errContent(err error) []mcp.Content {
	return []mcp.Content{mcp.NewTextContent(fmt.Sprintf("error: %v", err))}
}

func strArg(req mcp.CallToolRequest, name string) string {
	return mcp.ParseString(req, name, "")
}

// Real-time flights
func handleRealTimeFlights(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"depIata":     strArg(req, "depIata"),
			"arrIata":     strArg(req, "arrIata"),
			"depIcao":     strArg(req, "depIcao"),
			"arrIcao":     strArg(req, "arrIcao"),
			"airlineIata": strArg(req, "airlineIata"),
			"airlineIcao": strArg(req, "airlineIcao"),
			"flightIata":  strArg(req, "flightIata"),
			"flightIcao":  strArg(req, "flightIcao"),
			"flightNum":   strArg(req, "flightNum"),
			"regNum":      strArg(req, "regNum"),
			"hex":         strArg(req, "hex"),
			"flag":        strArg(req, "flag"),
			"limit":       strArg(req, "limit"),
		}
		result, err := client.Get("/flights", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Flights with callsign
func handleFlightsWithCallsign(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"callsign": strArg(req, "callsign"),
		}
		result, err := client.Get("/flights", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Historical flights
func handleHistoricalFlights(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"flight_date":   strArg(req, "flight_date"),
			"dep_iata":      strArg(req, "dep_iata"),
			"arr_iata":      strArg(req, "arr_iata"),
			"airline_iata":  strArg(req, "airline_iata"),
			"flight_iata":   strArg(req, "flight_iata"),
			"flight_number": strArg(req, "flight_number"),
			"limit":         strArg(req, "limit"),
			"offset":        strArg(req, "offset"),
		}
		result, err := client.Get("/historical", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Flight schedules
func handleFlightSchedules(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"iataCode": strArg(req, "iataCode"),
			"type":     strArg(req, "type"),
		}
		result, err := client.Get("/schedules", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Future flights
func handleFutureFlights(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"iataCode": strArg(req, "iataCode"),
			"type":     strArg(req, "type"),
			"date":     strArg(req, "date"),
		}
		result, err := client.Get("/flightsFuture", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Flight delay
func handleFlightDelay(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"iataCode":     strArg(req, "iataCode"),
			"type":         strArg(req, "type"),
			"delay":        strArg(req, "delay"),
			"airline_iata": strArg(req, "airline_iata"),
		}
		result, err := client.Get("/delays", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Flights by airline
func handleFlightsByAirline(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"airlineIata": strArg(req, "airlineIata"),
			"airlineIcao": strArg(req, "airlineIcao"),
			"limit":       strArg(req, "limit"),
		}
		result, err := client.Get("/flights", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Flight data by date
func handleFlightDataByDate(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"depIata":     strArg(req, "depIata"),
			"arrIata":     strArg(req, "arrIata"),
			"airlineIata": strArg(req, "airlineIata"),
			"flightNum":   strArg(req, "flightNum"),
			"limit":       strArg(req, "limit"),
		}
		result, err := client.Get("/flights", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Flight info by flight number
func handleFlightInfoByNumber(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"flightIata":  strArg(req, "flightIata"),
			"flightIcao":  strArg(req, "flightIcao"),
			"flightNum":   strArg(req, "flightNum"),
			"airlineIata": strArg(req, "airlineIata"),
		}
		result, err := client.Get("/flights", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Flight prices
func handleFlightPrices(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"origin":      strArg(req, "origin"),
			"destination": strArg(req, "destination"),
			"date":        strArg(req, "date"),
			"adults":      strArg(req, "adults"),
			"currency":    strArg(req, "currency"),
		}
		result, err := client.Get("/flight-prices", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Airports by filter
func handleAirportsByFilter(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"iataCode":     strArg(req, "iataCode"),
			"icaoCode":     strArg(req, "icaoCode"),
			"countryCode":  strArg(req, "countryCode"),
			"cityIataCode": strArg(req, "cityIataCode"),
			"nameContains": strArg(req, "nameContains"),
			"limit":        strArg(req, "limit"),
			"offset":       strArg(req, "offset"),
		}
		result, err := client.Get("/get-airports-by-filter", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Retrieve countries
func handleRetrieveCountries(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"limit":  strArg(req, "limit"),
			"offset": strArg(req, "offset"),
		}
		result, err := client.Get("/countries", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Countries by code
func handleCountriesByCode(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"code": strArg(req, "code"),
		}
		result, err := client.Get("/countries", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Cities by IATA
func handleCitiesByIata(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"iataCode":    strArg(req, "iataCode"),
			"countryCode": strArg(req, "countryCode"),
			"limit":       strArg(req, "limit"),
			"offset":      strArg(req, "offset"),
		}
		result, err := client.Get("/cities", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Retrieve airlines
func handleRetrieveAirlines(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"iata_code":    strArg(req, "iata_code"),
			"icao_code":    strArg(req, "icao_code"),
			"airline_name": strArg(req, "airline_name"),
			"country_code": strArg(req, "country_code"),
			"limit":        strArg(req, "limit"),
			"offset":       strArg(req, "offset"),
		}
		result, err := client.Get("/airlines", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}

// Airline routes
func handleAirlineRoutes(client *Client) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		params := map[string]string{
			"airline_iata": strArg(req, "airline_iata"),
			"airline_icao": strArg(req, "airline_icao"),
			"dep_iata":     strArg(req, "dep_iata"),
			"arr_iata":     strArg(req, "arr_iata"),
			"limit":        strArg(req, "limit"),
			"offset":       strArg(req, "offset"),
		}
		result, err := client.Get("/routes", params)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		content, err := resultToText(result)
		if err != nil {
			return &mcp.CallToolResult{Content: errContent(err)}, nil
		}
		return &mcp.CallToolResult{Content: content}, nil
	}
}
