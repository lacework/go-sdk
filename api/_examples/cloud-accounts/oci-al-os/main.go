package main

import (
	"fmt"
	"log"
	"os"

	"github.com/lacework/go-sdk/v2/api"
)

func main() {
	lacework, err := api.NewClient(os.Getenv("LW_ACCOUNT"),
		api.WithSubaccount(os.Getenv("LW_SUBACCOUNT")),
		api.WithApiKeys(os.Getenv("LW_API_KEY"), os.Getenv("LW_API_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := os.ReadFile(os.Getenv("OCI_PRIVATE_KEY_FILE"))
	if err != nil {
		log.Fatal(err)
	}

	// CompartmentID and ResourceName are the compartment_ocid and resource_name
	// outputs of the Lacework OCI audit log Terraform module.
	ociAlOsData := api.OciAlOsData{
		Credentials: api.OciAlOsCredentials{
			Fingerprint: "01:02:03:04:05:06:07:08:09:0A:0B:0C:0D:0E:0F",
			PrivateKey:  string(privateKey),
		},
		HomeRegion:    "us-sanjose-1",
		TenantID:      "ocid1.tenancy.oc1..abcdefghijklmnopqrstuvwxyz",
		TenantName:    "oci_tenant",
		UserOCID:      "ocid1.user.oc1..abcdefghijklmnopqrstuvwxyz",
		CompartmentID: "ocid1.compartment.oc1..abcdefghijklmnopqrstuvwxyz",
		ResourceName:  "lacework-oci-audit-a1b2c3",
	}

	ociCloudAccount := api.NewCloudAccount(
		"oci-al-os-from-golang",
		api.OciAlOsCloudAccount,
		ociAlOsData,
	)

	ociAlOsResponse, err := lacework.V2.CloudAccounts.Create(ociCloudAccount)
	if err != nil {
		log.Fatal(err)
	}

	// Output: Cloud Account created: THE-INTEGRATION-GUID
	fmt.Printf("Cloud Account created: %s", ociAlOsResponse.Data.IntgGuid)
}
