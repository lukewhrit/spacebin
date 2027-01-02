/*
/*
 * Copyright 2020-2026 Luke Whritenour

 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at

 *     http://www.apache.org/licenses/LICENSE-2.0

 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
*/

package server

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/lukewhrit/spacebin/internal/util"
)

// createDocument handles the shared logic between the CreateDocument and StaticCreateDocument handlers.
func createDocument(s *Server, w http.ResponseWriter, r *http.Request) (string, error) {
	// Parse body from HTML request
	body, err := util.HandleCreateBody(s.Config.MaxSize, r)

	if errors.Is(err, util.ErrEmptyContent) || (err == nil && body.Content == "") {
		return "", fmt.Errorf("bad request: %w", util.ErrEmptyContent)
	}

	if err != nil {
		return "", err
	}

	// Validate fields of body
	if err := util.ValidateBody(s.Config.MaxSize, body); err != nil {
		return "", fmt.Errorf("bad request: %v", err)
	}

	// The server can't read encrypted documents, but can make sure browsers will be able to
	if body.Encrypted {
		if err := util.ValidateEnvelope(body.Content); err != nil {
			return "", fmt.Errorf("bad request: %v", err)
		}
	}

	// Generate ID for document
	id := util.GenerateID(s.Config.IDType, s.Config.IDLength)

	// Track owner if authenticated
	username, _ := s.authenticatedUsername(r)

	// Add document in database
	if err := s.Database.CreateDocument(
		r.Context(),
		id,
		body.Content,
		username,
		body.Encrypted,
	); err != nil {
		return "", err
	}

	return id, nil
}

func (s *Server) CreateDocument(w http.ResponseWriter, r *http.Request) {
	// Create document, then pull it from the database
	id, err := createDocument(s, w, r)

	if err != nil {
		if strings.Contains(err.Error(), "bad request:") {
			util.WriteError(w, http.StatusBadRequest, err)
			return
		} else {
			util.WriteError(w, http.StatusInternalServerError, err)
			return
		}
	}

	document, err := s.Database.GetDocument(r.Context(), id)

	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	// Respond to request with Document object
	util.WriteJSON(w, http.StatusOK, document)
}

func (s *Server) StaticCreateDocument(w http.ResponseWriter, r *http.Request) {
	// Create document, then pull it from the database
	id, err := createDocument(s, w, r)

	if errors.Is(err, util.ErrEmptyContent) {
		// Send the visitor back to the editor rather than to an error page
		username, _ := s.authenticatedUsername(r)

		w.WriteHeader(http.StatusBadRequest)
		render(w, "index.html", s.pageData(username, map[string]any{
			"Error": util.ErrEmptyContent.Error(),
		}))
		return
	}

	if err != nil {
		if strings.Contains(err.Error(), "bad request:") {
			util.RenderError(&resources, w, http.StatusBadRequest, err)
			return
		} else {
			util.RenderError(&resources, w, http.StatusInternalServerError, err)
			return
		}
	}

	document, err := s.Database.GetDocument(r.Context(), id)

	if err != nil {
		util.RenderError(&resources, w, http.StatusInternalServerError, err)
		return
	}

	// Redirect to document view page
	http.Redirect(w, r, fmt.Sprintf("/%s", document.ID), http.StatusMovedPermanently)
}
