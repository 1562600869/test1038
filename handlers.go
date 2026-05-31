package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func errorResponse(w http.ResponseWriter, err error) {
	jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
}

func PartsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		parts, err := GetAllParts()
		if err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, parts, http.StatusOK)

	case "POST":
		var p Part
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			errorResponse(w, err)
			return
		}
		if err := CreatePart(&p); err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, p, http.StatusCreated)

	case "PUT":
		var p Part
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			errorResponse(w, err)
			return
		}
		if err := UpdatePart(&p); err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, p, http.StatusOK)

	case "DELETE":
		idStr := strings.TrimPrefix(r.URL.Path, "/api/parts/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			errorResponse(w, err)
			return
		}
		if err := DeletePart(id); err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, nil, http.StatusOK)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func LowStockHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	parts, err := GetLowStockParts()
	if err != nil {
		errorResponse(w, err)
		return
	}
	jsonResponse(w, parts, http.StatusOK)
}

func OrdersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		orders, err := GetAllOrders()
		if err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, orders, http.StatusOK)

	case "POST":
		var o WorkOrder
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			errorResponse(w, err)
			return
		}
		if err := CreateOrder(&o); err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, o, http.StatusCreated)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func OrderStatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "PUT" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, err)
		return
	}
	if err := UpdateOrderStatus(req.ID, req.Status); err != nil {
		errorResponse(w, err)
		return
	}
	jsonResponse(w, map[string]string{"status": "ok"}, http.StatusOK)
}

func OrderPartsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	orderID, err := strconv.Atoi(pathParts[2])
	if err != nil {
		errorResponse(w, err)
		return
	}

	switch r.Method {
	case "GET":
		parts, err := GetOrderParts(orderID)
		if err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, parts, http.StatusOK)

	case "POST":
		var req struct {
			PartID   int `json:"part_id"`
			Quantity int `json:"quantity"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			errorResponse(w, err)
			return
		}
		if err := AddOrderPart(orderID, req.PartID, req.Quantity); err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, map[string]string{"status": "ok"}, http.StatusCreated)

	case "DELETE":
		idStr := pathParts[len(pathParts)-1]
		id, err := strconv.Atoi(idStr)
		if err != nil {
			errorResponse(w, err)
			return
		}
		if err := RemoveOrderPart(id); err != nil {
			errorResponse(w, err)
			return
		}
		jsonResponse(w, nil, http.StatusOK)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func StatsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	stats, err := GetMonthlyStats()
	if err != nil {
		errorResponse(w, err)
		return
	}
	jsonResponse(w, stats, http.StatusOK)
}
