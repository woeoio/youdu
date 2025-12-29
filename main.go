package youdu

type tools struct {
	Desc string
}

type Sso struct {
	Desc            string
	Server          string
	Buin            int
	Secret          string
	YouduDBServer   string
	YouduDBPort     string
	YouduDBUser     string
	YouduDBPassword string
}
type Appmsg struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

type orgDept struct {
	Desc string
}
type orgUser struct {
	Desc string
}

type Org struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
	Dept          orgDept
	User          orgUser
}

type ThirdAuth struct {
	Desc          string
	Server        string
	Buin          int
	AppId         string
	EncodedAesKey string
}

// 实例

var Tools = tools{"youdu tools"}

// var AppMsg = appmsg{"youdu appmsg"}
// var Org = org{"youdu org", orgDept{"youdu org dept"}, orgUser{"youdu org user"}}
