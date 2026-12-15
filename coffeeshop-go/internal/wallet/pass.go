package wallet

import (
	"encoding/json"
	"fmt"
)

type StampPassInput struct {
	ShopName       string
	Serial         string
	StampsCount    int
	StampsRequired int
	AuthToken      string
	PassTypeID     string
	TeamID         string
	WebServiceURL  string
	GoogleIssuerID string
	GoogleClassID  string
}

type StampPassFields struct {
	Description          string
	OrganizationName     string
	SerialNumber         string
	BarcodeMessage       string
	StampProgress        string
	AuthenticationToken  string
	PassTypeIdentifier   string
	TeamIdentifier       string
	WebServiceURL        string
}

func BuildStampPassFields(in StampPassInput) StampPassFields {
	return StampPassFields{
		Description:         fmt.Sprintf("%s stamp card", in.ShopName),
		OrganizationName:    in.ShopName,
		SerialNumber:        in.Serial,
		BarcodeMessage:      in.Serial,
		StampProgress:       fmt.Sprintf("%d / %d", in.StampsCount, in.StampsRequired),
		AuthenticationToken: in.AuthToken,
		PassTypeIdentifier:  in.PassTypeID,
		TeamIdentifier:      in.TeamID,
		WebServiceURL:       in.WebServiceURL,
	}
}

func BuildApplePassJSON(fields StampPassFields) ([]byte, error) {
	payload := map[string]interface{}{
		"formatVersion":       1,
		"passTypeIdentifier":  fields.PassTypeIdentifier,
		"serialNumber":        fields.SerialNumber,
		"teamIdentifier":      fields.TeamIdentifier,
		"organizationName":    fields.OrganizationName,
		"description":         fields.Description,
		"authenticationToken": fields.AuthenticationToken,
		"webServiceURL":       fields.WebServiceURL,
		"barcode": map[string]interface{}{
			"format":          "PKBarcodeFormatQR",
			"message":         fields.BarcodeMessage,
			"messageEncoding": "iso-8859-1",
		},
		"storeCard": map[string]interface{}{
			"primaryFields": []map[string]string{
				{"key": "progress", "label": "Stamps", "value": fields.StampProgress},
			},
			"secondaryFields": []map[string]string{
				{"key": "shop", "label": "Shop", "value": fields.OrganizationName},
			},
		},
	}
	return json.Marshal(payload)
}

type GooglePassObject struct {
	ID            string `json:"id"`
	ClassID       string `json:"classId"`
	State         string `json:"state"`
	Barcode       struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	} `json:"barcode"`
	LoyaltyPoints struct {
		Balance struct {
			String string `json:"string"`
		} `json:"balance"`
		Label string `json:"label"`
	} `json:"loyaltyPoints"`
	AccountName string `json:"accountName"`
}

func BuildGooglePassObject(in StampPassInput) GooglePassObject {
	classID := in.GoogleClassID
	if classID == "" {
		classID = "stamp"
	}
	var obj GooglePassObject
	obj.ID = fmt.Sprintf("%s.%s", in.GoogleIssuerID, in.Serial)
	obj.ClassID = fmt.Sprintf("%s.%s", in.GoogleIssuerID, classID)
	obj.State = "ACTIVE"
	obj.Barcode.Type = "QR_CODE"
	obj.Barcode.Value = in.Serial
	obj.LoyaltyPoints.Balance.String = fmt.Sprintf("%d / %d", in.StampsCount, in.StampsRequired)
	obj.LoyaltyPoints.Label = "Stamps"
	obj.AccountName = in.ShopName
	return obj
}

// BuildPassBundle returns a JSON representation suitable for tests and non-signed delivery.
// Production Apple .pkpass signing requires platform certs configured via Config.
func BuildPassBundle(cfg Config, in StampPassInput) ([]byte, string, error) {
	if !cfg.IssuanceEnabled() {
		return nil, "", fmt.Errorf("wallet issuance disabled")
	}
	if cfg.AppleEnabled() {
		in.PassTypeID = cfg.ApplePassTypeID
		in.TeamID = cfg.AppleTeamID
		fields := BuildStampPassFields(in)
		raw, err := BuildApplePassJSON(fields)
		if err != nil {
			return nil, "", err
		}
		return raw, "application/vnd.apple.pkpass+json", nil
	}
	in.GoogleIssuerID = cfg.GoogleIssuerID
	obj := BuildGooglePassObject(in)
	raw, err := json.Marshal(obj)
	if err != nil {
		return nil, "", err
	}
	return raw, "application/json", nil
}
