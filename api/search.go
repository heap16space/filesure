// Vercel runs each file in /api as a serverless function.
package handler

import (
	"net/http"

	"companysearch/pkg/httpapi"
)

func Handler(w http.ResponseWriter, r *http.Request) { httpapi.Search(w, r) }
