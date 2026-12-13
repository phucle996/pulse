package main

import (
	"strings"

	"pulse/internal/pulsekit"
)

type AuthService struct {
	repo *AuthRepo
}

func (s *AuthService) Register(secret []byte, username, password, displayName, bio string) (int, string) {
	username = strings.ToLower(strings.TrimSpace(username))
	displayName = strings.TrimSpace(displayName)
	bio = strings.TrimSpace(bio)

	if !pulsekit.ValidUsername(username) {
		return 400, `{"error":"username must be 3-32 lowercase alphanumeric or underscore"}`
	}
	if len(password) < 6 {
		return 400, `{"error":"password must be at least 6 characters"}`
	}
	if displayName == "" {
		displayName = username
	}
	pwHash := pulsekit.HashPassword("p_"+username, password)
	payload, ok := s.repo.InsertUser(username, pwHash, displayName, bio)
	if !ok {
		return 500, `{"error":"registration failed"}`
	}
	if payload == "" {
		return 409, `{"error":"username already exists"}`
	}
	tok := pulsekit.IssueJWT(secret, username, "member")
	return 201, `{"user":` + payload + `,"token":"` + tok + `","expires_in":86400}`
}

func (s *AuthService) Login(secret []byte, username, password string) (int, string) {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" || password == "" {
		return 400, `{"error":"username and password are required"}`
	}
	payload, ok := s.repo.FindCredentials(username)
	if !ok || payload == "" {
		return 401, `{"error":"invalid credentials"}`
	}
	storedHash := pulsekit.ExtractJSONString(payload, "password_hash")
	if !pulsekit.VerifyPassword(storedHash, password) {
		return 401, `{"error":"invalid credentials"}`
	}
	role := pulsekit.ExtractJSONString(payload, "role")
	if role == "" {
		role = "member"
	}
	tok := pulsekit.IssueJWT(secret, username, role)
	return 200, `{"token":"` + tok + `","username":"` + pulsekit.EscapeJSON(username) + `","role":"` + pulsekit.EscapeJSON(role) + `","expires_in":86400}`
}

func (s *AuthService) GetProfile(target, viewer string) (int, string) {
	target = strings.ToLower(strings.TrimSpace(target))
	payload, ok := s.repo.FindProfile(target, viewer)
	if !ok {
		return 500, `{"error":"failed to load profile"}`
	}
	if payload == "" {
		return 404, `{"error":"user not found"}`
	}
	return 200, payload
}

func (s *AuthService) UpdateProfile(user, displayName, bio string) (int, string) {
	displayName = strings.TrimSpace(displayName)
	bio = strings.TrimSpace(bio)
	if displayName == "" {
		displayName = user
	}
	if !s.repo.UpdateProfile(user, displayName, bio) {
		return 500, `{"error":"failed to update profile"}`
	}
	return s.GetProfile(user, user)
}

func (s *AuthService) ListSuggested(viewer string, limit int) (int, string) {
	payload, ok := s.repo.ListSuggested(viewer, limit)
	if !ok || payload == "" {
		return 500, `{"error":"failed to list users"}`
	}
	return 200, payload
}

func (s *AuthService) ToggleFollow(actor, target string) (int, string) {
	target = strings.ToLower(strings.TrimSpace(target))
	if target == "" || target == actor {
		return 400, `{"error":"cannot follow yourself"}`
	}
	payload, ok := s.repo.ToggleFollow(actor, target)
	if !ok {
		return 500, `{"error":"follow update failed"}`
	}
	if payload == "" {
		return 404, `{"error":"user not found"}`
	}
	return 200, payload
}
