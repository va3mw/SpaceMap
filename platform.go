package main

// DriveInfo describes one mounted volume.
type DriveInfo struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	FS    string `json:"fs"`
	Total int64  `json:"total"`
	Free  int64  `json:"free"`
	Type  string `json:"type"`
}
