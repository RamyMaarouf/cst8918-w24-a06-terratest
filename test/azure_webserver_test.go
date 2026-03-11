package test

import (
	"testing"

	"github.com/gruntwork-io/terratest/modules/azure"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

// You normally want to run this under a separate "Testing" subscription
// For lab purposes you will use your assigned subscription under the Cloud Dev/Ops program tenant
var subscriptionID string = "774e59ed-c9d4-42d6-8dd2-34e81b3d6d7e"

func TestAzureLinuxVMCreation(t *testing.T) {
    terraformOptions := &terraform.Options{
        // The path to where our Terraform code is located
        TerraformDir: "../",
        // Override the default terraform variables
        Vars: map[string]interface{}{
            "labelPrefix": "maar0006",
        },
    }

    // This ensures resources are cleaned up at the end of the test
    defer terraform.Destroy(t, terraformOptions)

    // STEP 1: Run `terraform init` and `terraform apply`. 
    // The test will stop here if there are deployment errors.
    terraform.InitAndApply(t, terraformOptions)

    // STEP 2: Pull the actual names from your Terraform 'outputs'
    vmName := terraform.Output(t, terraformOptions, "vm_name")
    resourceGroupName := terraform.Output(t, terraformOptions, "resource_group_name")
    nicName := terraform.Output(t, terraformOptions, "nic_name")

    // STEP 3: Run the Assertions (The Lab Requirements)
    
    // Check 1: Confirm VM exists
    assert.True(t, azure.VirtualMachineExists(t, vmName, resourceGroupName, subscriptionID))

    // Check 2: Confirm NIC exists
    assert.True(t, azure.NetworkInterfaceExists(t, nicName, resourceGroupName, subscriptionID))

    // Check 3: Confirm Ubuntu version
    vm := azure.GetVirtualMachine(t, vmName, resourceGroupName, subscriptionID)
    assert.Equal(t, "22_04-lts-gen2", *vm.StorageProfile.ImageReference.Sku)
}