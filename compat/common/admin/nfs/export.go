package nfs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
)

// Commander accepts JSON commands with optional binary input.
type Commander interface{ commands.RadosBufferCommander }

// Admin operates on NFS exports through a borrowed connection.
type Admin struct{ conn Commander }

// NewFromConn retains conn. The caller remains responsible for closing it.
func NewFromConn(conn Commander) *Admin { return &Admin{conn: conn} }

func (a *Admin) request(command any, input []byte) ([]byte, error) {
	data, err := json.Marshal(command)
	if err != nil {
		return nil, err
	}
	args := [][]byte{data}
	var body []byte
	var status string
	if input == nil {
		body, status, err = a.conn.MgrCommand(args)
	} else {
		body, status, err = a.conn.MgrCommandWithInputBuffer(args, input)
	}
	if status != "" {
		if err != nil {
			return nil, fmt.Errorf("%w: %q", err, status)
		}
		return nil, fmt.Errorf("response status not empty: %q", status)
	}
	return body, err
}

func command(op, clusterID string) map[string]string {
	return map[string]string{"prefix": "nfs export " + op, "cluster_id": clusterID, "format": "json"}
}

// CreateCephFSExport creates a CephFS-backed export in spec.ClusterID.
func (a *Admin) CreateCephFSExport(spec CephFSExportSpec) (*ExportResult, error) {
	req := struct {
		Prefix string `json:"prefix"`
		Format string `json:"format"`
		CephFSExportSpec
	}{"nfs export create cephfs", "json", spec}
	body, err := a.request(req, nil)
	if err != nil {
		return nil, err
	}
	var result ExportResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RemoveExport unpublishes the export at pseudoPath.
func (a *Admin) RemoveExport(clusterID, pseudoPath string) error {
	req := command("rm", clusterID)
	req["pseudo_path"] = pseudoPath
	body, err := a.request(req, nil)
	if err != nil {
		return err
	}
	if len(body) > 0 && !bytes.HasPrefix(body, []byte("Successfully deleted export")) {
		return errors.New("response body not empty")
	}
	return nil
}

// ListDetailedExports returns the full configuration of each export in the cluster.
func (a *Admin) ListDetailedExports(clusterID string) ([]ExportInfo, error) {
	req := command("ls", clusterID)
	req["detailed"] = "true"
	body, err := a.request(req, nil)
	if err != nil {
		return nil, err
	}
	var exports []ExportInfo
	if err := json.Unmarshal(body, &exports); err != nil {
		return nil, err
	}
	return exports, nil
}

// ExportInfo looks up one export. Empty replies indicate a missing export.
func (a *Admin) ExportInfo(clusterID, pseudoPath string) (ExportInfo, error) {
	req := command("info", clusterID)
	req["pseudo_path"] = pseudoPath
	body, err := a.request(req, nil)
	if err != nil {
		return ExportInfo{}, err
	}
	var fields map[string]json.RawMessage
	if len(body) == 0 || json.Unmarshal(body, &fields) == nil && len(fields) == 0 {
		return ExportInfo{}, errors.New("No export info found")
	}
	var info ExportInfo
	err = json.Unmarshal(body, &info)
	return info, err
}

// ApplyExportInfo creates or updates a single export and checks every reported state.
func (a *Admin) ApplyExportInfo(clusterID string, info ExportInfo) error {
	input, err := json.Marshal(info)
	if err != nil {
		return err
	}
	body, err := a.request(command("apply", clusterID), input)
	if err != nil {
		return err
	}
	var results []struct{ Pseudo, State string }
	if err := json.Unmarshal(body, &results); err != nil {
		return err
	}
	for _, r := range results {
		if r.State != "added" && r.State != "updated" {
			return fmt.Errorf("apply returned unknown state %s for pseudo %s", r.State, r.Pseudo)
		}
	}
	return nil
}
