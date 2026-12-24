package netbox

import (
	"fmt"
	"net/netip"

	"github.com/netbox-community/go-netbox/v3/netbox/client"
	"github.com/netbox-community/go-netbox/v3/netbox/client/dcim"
	"github.com/netbox-community/go-netbox/v3/netbox/models"
)

// Extracted from netbox/models/device's Device, but reduced to basic
// Go types to make it easier to work with the subset that I care
// about.
type Device struct {
	CustomFields       map[string]any
	DeviceRole         string          // DeviceRole.Name
	DeviceType         string          // DeviceType.Model
	DeviceManufacturer string          // DeviceType.Manufacturer.Name
	Display            string          // Display
	ID                 int64           // ID
	Location           string          // Location.Name
	Name               string          // Name
	ParentDeviceID     int64           // ParentDevice.ID
	Platform           string          // Platform.Name
	PrimaryIP          netip.Prefix    // PrimaryIP.Address
	PrimaryIP4         netip.Prefix    // PrimaryIP4.Address
	PrimaryIP6         netip.Prefix    // PrimaryIP6.Address
	Tags               map[string]bool // Tags.Name -> true
}

type Devices []*Device

func dcimDeviceToDevice(dev *models.DeviceWithConfigContext) (*Device, error) {
	d := &Device{
		CustomFields: make(map[string]any),
		Display:      dev.Display,
		ID:           dev.ID,
		Name:         *dev.Name,
		Tags:         make(map[string]bool),
	}

	//		if dev.CustomFields != nil {
	//		}
	if dev.DeviceRole != nil {
		d.DeviceRole = *dev.DeviceRole.Name
	}
	if dev.DeviceType != nil {
		d.DeviceType = *dev.DeviceType.Model
		if dev.DeviceType.Manufacturer != nil {
			d.DeviceType = *dev.DeviceType.Manufacturer.Name
		}
	}
	if dev.Location != nil {
		d.Location = *dev.Location.Name
	}
	if dev.ParentDevice != nil {
		d.ParentDeviceID = dev.ParentDevice.ID
	}
	if dev.Platform != nil {
		d.Platform = *dev.Platform.Name
	}
	if dev.PrimaryIP != nil {
		d.PrimaryIP = netip.MustParsePrefix(*dev.PrimaryIP.Address)
	}
	if dev.PrimaryIp4 != nil {
		d.PrimaryIP4 = netip.MustParsePrefix(*dev.PrimaryIp4.Address)
	}
	if dev.PrimaryIp6 != nil {
		d.PrimaryIP6 = netip.MustParsePrefix(*dev.PrimaryIp6.Address)
	}

	//		for _, cf := range results.custom_fields {
	//			d.CustomFields[
	//		}

	for _, t := range dev.Tags {
		d.Tags[*t.Name] = true
	}

	return d, nil
}

func ListDevices(c *client.NetBoxAPI) (Devices, error) {
	limit := int64(0)

	r := dcim.NewDcimDevicesListParams()
	r.Limit = &limit

	results, err := listAll(func(offset int64) ([]*models.DeviceWithConfigContext, *int64, error) {
		r.Offset = &offset
		rs, err := c.Dcim.DcimDevicesList(r, nil)
		if err != nil {
			return nil, nil, err
		}
		return rs.Payload.Results, rs.Payload.Count, nil
	})
	if err != nil {
		return nil, err
	}

	devs := make(Devices, len(results))
	for i, result := range results {
		d, err := dcimDeviceToDevice(result)
		if err != nil {
			return nil, err
		}

		devs[i] = d
	}

	return devs, nil
}

func GetDevice(c *client.NetBoxAPI, id int64) (*Device, error) {
	limit := int64(0)
	idStr := fmt.Sprint(id)

	r := dcim.NewDcimDevicesListParams()
	r.Limit = &limit
	r.ID = &idStr

	rs, err := c.Dcim.DcimDevicesList(r, nil)
	if err != nil {
		return nil, err
	}

	return dcimDeviceToDevice(rs.Payload.Results[0])
}
