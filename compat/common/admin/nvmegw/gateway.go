// Package nvmegw manages NVMe-oF gateway registrations using the go-ceph API.
package nvmegw

import (
	"github.com/JSYoo5B/ceph-client-go/compat/common/commands"
	"github.com/JSYoo5B/ceph-client-go/internal/admin"
)

// Admin manages gateway records on the monitors.
type Admin struct{ conn commands.RadosCommander }

// NewFromConn borrows the caller's connection.
func NewFromConn(conn commands.RadosCommander) *Admin { return &Admin{conn: conn} }

// GatewayList reports the current gateway group and ANA assignments.
type GatewayList struct {
	Epoch             int           `json:"epoch"`
	Pool              string        `json:"pool"`
	Group             string        `json:"group"`
	Features          string        `json:"features"`
	RebalanceANAGroup int           `json:"rebalance_ana_group,omitempty"`
	GatewayEpoch      int           `json:"GW-epoch,omitempty"`
	ANAGroupList      string        `json:"Anagrp list,omitempty"`
	Gateways          []GatewayInfo `json:"Created Gateways:,omitempty"`
}

// GatewayInfo describes the membership and availability of one gateway.
type GatewayInfo struct {
	ID                   string `json:"gw-id"`
	ANAGroupID           int    `json:"anagrp-id"`
	PerformedFullStartup int    `json:"performed-full-startup"`
	Availability         string `json:"Availability"`
	ANAStates            string `json:"ana states"`
}

func gatewayCommand(action, pool, group string) map[string]string {
	return map[string]string{"prefix": "nvme-gw " + action, "format": "json", "pool": pool, "group": group}
}

// CreateGateway registers id in the given pool and group.
func (a *Admin) CreateGateway(id, pool, group string) error {
	req := gatewayCommand("create", pool, group)
	req["id"] = id
	return admin.Query(a.conn, req, nil)
}

// DeleteGateway removes the registration for id from the given pool and group.
func (a *Admin) DeleteGateway(id, pool, group string) error {
	req := gatewayCommand("delete", pool, group)
	req["id"] = id
	return admin.Query(a.conn, req, nil)
}

// ShowGateways reads the gateway map for a pool and group.
func (a *Admin) ShowGateways(pool, group string) (*GatewayList, error) {
	var result GatewayList
	if err := admin.Query(a.conn, gatewayCommand("show", pool, group), &result); err != nil {
		return nil, err
	}
	return &result, nil
}
