package main

import (
	"fmt"

	"customer-version-manager/backend/internal/model"
	"customer-version-manager/backend/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
)

var configFile = "etc/config.yaml"

type Config struct {
	Host string
	Port int
	Database struct {
		DSN string
	}
}

func main() {
	var c Config
	conf.MustLoad(configFile, &c)

	svcCtx := svc.NewServiceContext(svc.Config{
		DBPath: c.Database.DSN,
	})

	customers := []*model.Customer{
		{KeyID: "VIRTUAL-KEY", LicNo: "B97B0D972D8AE6C9D730", Timestamp: "2025-07-06T16:09:02", Ver: "SCP6.11.1-2025-05-21_18:44:57", UpVer: "", Customer: "四川省武都引水工程运管中心"},
		{KeyID: "20221109A0000516", LicNo: "8B022B3E79FF1A3A28C7", Timestamp: "2025-07-06T12:42:34", Ver: "SCP6.11.1-2025-05-21_18:49:43", UpVer: "SP_SCP_fix-col01_6111-20250616", Customer: "振德医疗用品股份有限公司"},
		{KeyID: "VIRTUAL-KEY", LicNo: "4E4C245E43B2EACB6BC3", Timestamp: "2025-07-06T12:24:43", Ver: "SCP6.11.1-2025-05-21_18:49:43", UpVer: "", Customer: "SXF_TEST"},
		{KeyID: "VIRTUAL-KEY", LicNo: "5E0A30646ED7981F330D", Timestamp: "2025-07-06T09:02:55", Ver: "SCP6.11.1-2025-05-21_18:49:43", UpVer: "SP_SCP_fix-col01_6111-20250616", Customer: "江苏华帝海洋工程设备制造有限公司"},
		{KeyID: "VIRTUAL-KEY", LicNo: "04E05A2F5945045735B3", Timestamp: "2025-07-05T21:16:12", Ver: "SCP6.10.0R1-2024-07-08_22:24:17", UpVer: "SCP6.11.1-2025-05-21_18:44:57", Customer: "东莞市厚街医院"},
		{KeyID: "VIRTUAL-KEY", LicNo: "A583CCE38DAFA696F00A", Timestamp: "2025-07-05T15:40:50", Ver: "SCP6.11.1-2025-05-21_18:49:43", UpVer: "", Customer: "安士制药（中山）有限公司"},
		{KeyID: "VIRTUAL-KEY", LicNo: "BD0523B89C70F2BE1196", Timestamp: "2025-07-05T14:19:46", Ver: "SCP6.11.1-2025-05-21_18:49:43", UpVer: "", Customer: "信达资本管理有限公司"},
		{KeyID: "VIRTUAL-KEY", LicNo: "4E1F512BAC6BB1E95E07", Timestamp: "2025-07-05T14:00:12", Ver: "SCP6.11.1-2025-05-21_18:49:43", UpVer: "", Customer: "泸定县文化广播电视和旅游局（泸定县文物局）"},
	}

	for _, c := range customers {
		if err := svcCtx.CustomerModel.Insert(c); err != nil {
			fmt.Printf("Insert error: %v\n", err)
		} else {
			fmt.Printf("Inserted: %s\n", c.Customer)
		}
	}

	fmt.Println("Done!")
}