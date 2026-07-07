package cmd

import (
	"testing"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

type mockMsg struct {
	id string
}

type MockDataProvider struct {
	lastMethodCall string
	lastArg        string
}

func (m *MockDataProvider) FetchTopArtists(timeRange string) tea.Cmd {
	m.lastMethodCall = "FetchTopArtists"
	m.lastArg = timeRange
	return func() tea.Msg {
		return mockMsg{"FetchTopArtists_" + timeRange}
	}
}

func (m *MockDataProvider) FetchTopSongs(timeRange string) tea.Cmd {
	m.lastMethodCall = "FetchTopSongs"
	m.lastArg = timeRange
	return func() tea.Msg {
		return mockMsg{"FetchTopSongs_" + timeRange}
	}
}

func (m *MockDataProvider) FetchArtistsPage(url string) tea.Cmd {
	m.lastMethodCall = "FetchArtistsPage"
	m.lastArg = url
	return func() tea.Msg {
		return mockMsg{"FetchArtistsPage_" + url}
	}
}

func (m *MockDataProvider) FetchSongsPage(url string) tea.Cmd {
	m.lastMethodCall = "FetchSongsPage"
	m.lastArg = url
	return func() tea.Msg {
		return mockMsg{"FetchSongsPage_" + url}
	}
}

func TestAppModel_Update_DataProvider(t *testing.T) {
	mockProvider := &MockDataProvider{}
	m := appModel{
		currentView: viewMenu,
		provider:    mockProvider,
		artistTable: table.New(),
		songTable:   table.New(),
	}

	tests := []struct {
		name         string
		msg          tea.KeyMsg
		expectedCmdID string
	}{
		{
			name:         "Press a in Menu View",
			msg:          tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}},
			expectedCmdID: "FetchTopArtists_medium_term",
		},
		{
			name:         "Press s in Menu View",
			msg:          tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}},
			expectedCmdID: "FetchTopSongs_medium_term",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cmd := m.Update(tt.msg)
			if cmd == nil {
				t.Fatalf("expected cmd, got nil")
			}
			msg := cmd()
			if mock, ok := msg.(mockMsg); ok {
				if mock.id != tt.expectedCmdID {
					t.Errorf("expected cmd msg id %s, got %s", tt.expectedCmdID, mock.id)
				}
			} else {
				t.Errorf("expected mockMsg, got %T", msg)
			}
		})
	}
}

func TestAppModel_Update_Pagination(t *testing.T) {
	mockProvider := &MockDataProvider{}
	m := appModel{
		currentView: viewArtists,
		provider:    mockProvider,
		artists: APIResponse{
			Next: "next_url",
			Prev: "prev_url",
		},
		artistTable: table.New(),
	}

	// Test Next
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if cmd == nil {
		t.Fatalf("expected cmd for Next, got nil")
	}
	msg := cmd()
	if mock, ok := msg.(mockMsg); ok {
		if mock.id != "FetchArtistsPage_next_url" {
			t.Errorf("expected FetchArtistsPage_next_url, got %s", mock.id)
		}
	} else {
		t.Errorf("expected mockMsg, got %T", msg)
	}

	// Test Prev
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if cmd == nil {
		t.Fatalf("expected cmd for Prev, got nil")
	}
	msg = cmd()
	if mock, ok := msg.(mockMsg); ok {
		if mock.id != "FetchArtistsPage_prev_url" {
			t.Errorf("expected FetchArtistsPage_prev_url, got %s", mock.id)
		}
	} else {
		t.Errorf("expected mockMsg, got %T", msg)
	}
}
