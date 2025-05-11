package youdu

import "fmt"

func TestyouduDB() {
	sso := Sso{
		Buin:            1000000,
		Server:          "https://api.youdu.qq.com",
		YouduDBServer:   "100.109.74.123",
		YouduDBPort:     "3306",
		YouduDBUser:     "root",
		YouduDBPassword: "root",
	}
	err := sso.SaveSecret("test")
	if err != nil {
		fmt.Println("测试有度数据库失败：" + err.Error())
		return
	}
	fmt.Println("测试有度数据库成功")

}
