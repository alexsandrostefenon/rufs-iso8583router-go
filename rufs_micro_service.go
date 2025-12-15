package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/gorilla/websocket"
)

type RufsGroupOwner struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type Route struct {
	Path        string `json:"path"`
	Controller  string `json:"controller"`
	TemplateUrl string `json:"templateUrl"`
}

type MenuItem struct {
	Menu  string `json:"menu"`
	Label string `json:"label"`
	Path  string `json:"path"`
}

type Role struct {
	Path string `json:"path"`
	Mask int    `json:"mask"`
}

type RufsUserProteced struct {
	Id             int    `json:"id"`
	Name           string `json:"name"`
	RufsGroupOwner int    `json:"rufsGroupOwner"`
	Groups         []int  `json:"groups"`
	Roles          []Role `json:"roles"`
}

type RufsUserPublic struct {
	Routes []Route             `json:"routes"`
	Menu   map[string]MenuItem `json:"menu"`
	Path   string              `json:"path"`
}

type RufsUser struct {
	RufsUserProteced
	RufsUserPublic
	FullName string `json:"fullName"`
	Password string `json:"password"`
}

type TokenPayload struct {
	RufsUserProteced
	Ip string `json:"ip"`
}

type LoginResponse struct {
	TokenPayload
	RufsUserPublic
	JwtHeader string   `json:"jwtHeader"`
	Title     string   `json:"title"`
	Openapi   *OpenApi `json:"openapi"`
}

type RufsClaims struct {
	*jwt.StandardClaims
	TokenPayload
}

type EntityManager interface {
	Connect() error
	Find(tableName string, fields map[string]any, orderBy []string) ([]map[string]any, error)
	FindOne(tableName string, fields map[string]any) (map[string]any, error)
	Insert(tableName string, obj map[string]any) (map[string]any, error)
	Update(tableName string, key map[string]any, obj map[string]any) (map[string]any, error)
	DeleteOne(tableName string, key map[string]any) error
	UpdateOpenApi(openapi *OpenApi, options FillOpenApiOptions) error
	CreateTable(name string, schema *Schema) (sql.Result, error)
}

type RufsParams struct {
	AppName                string
	Port                   uint16
	ApiPath                string
	RequestBodyContentType string
	OpenapiFileName        string
}

type RufsMicroService struct {
	Params                    *RufsParams
	Openapi                   *OpenApi
	EntityManager             *DbClientSql
	WsServerConnectionsTokens map[string]*RufsClaims
	wsServerConnections       map[string]*websocket.Conn
}

func (rms *RufsMicroService) authenticateUser(userName string, userPassword string, remoteAddr string) (*LoginResponse, error) {
	entityManager := rms.EntityManager

	time.Sleep(100 * time.Millisecond)
	user := &RufsUser{}

	if userMap, err := entityManager.FindOne(rms.Openapi, "rufsUser", map[string]any{"name": userName}); err == nil {
		data, _ := json.Marshal(userMap)

		if err := json.Unmarshal(data, user); err != nil {
			UtilsShowJsonUnmarshalError(string(data), err)
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("[RufsMicroService.authenticateUser] internal error : %s", err)
	}

	if len(user.Password) > 0 && user.Password != userPassword {
		return nil, errors.New("Don't match user and password.")
	}

	loginResponse := &LoginResponse{TokenPayload: TokenPayload{Ip: remoteAddr, RufsUserProteced: RufsUserProteced{Name: userName}}}
	loginResponse.Title = user.Name
	loginResponse.Id = user.Id
	loginResponse.RufsGroupOwner = user.RufsGroupOwner
	loginResponse.Roles = user.Roles
	loginResponse.Routes = user.Routes
	loginResponse.Path = user.Path
	loginResponse.Menu = user.Menu

	if loginResponse.RufsGroupOwner > 0 {
		/*
			const item = OpenApi.getPrimaryKeyForeign(this.openapi, "rufsUser", "rufsGroupOwner", user)
			return entityManager.findOne("rufsGroupOwner", item.primaryKey).then(rufsGroupOwner => {
				if (rufsGroupOwner != null) loginResponse.title = rufsGroupOwner.name + " - " + userName;
				return loginResponse
			})
		*/
	}

	if list, err := entityManager.Find(rms.Openapi, "rufsGroupUser", map[string]any{"rufsUser": loginResponse.Id}, []string{}); err == nil {
		for _, item := range list {
			loginResponse.Groups = append(loginResponse.Groups, int(item["rufsGroup"].(int64)))
		}
	} else {
		return nil, fmt.Errorf("[RufsMicroService.authenticateUser] internal error : %s", err)
	}

	return loginResponse, nil
}

func (rms *RufsMicroService) OnRequest(req *http.Request) Response {
	if strings.HasSuffix(req.URL.Path, "/login") {
		loginRequest := map[string]string{}
		err := json.NewDecoder(req.Body).Decode(&loginRequest)

		if err != nil {
			return ResponseUnauthorized(fmt.Sprint(err))
		}

		userName, ok := loginRequest["user"]

		if !ok {
			return ResponseBadRequest(fmt.Sprint("[RufsMicroService.OnRequest.login] missing field 'user'"))
		}

		password, ok := loginRequest["password"]

		if !ok {
			return ResponseBadRequest(fmt.Sprint("[RufsMicroService.OnRequest.login] missing field 'password'"))
		}

		if loginResponse, err := rms.authenticateUser(userName, password, req.RemoteAddr); err == nil {
			if userName == "admin" {
				loginResponse.Openapi = rms.Openapi
			} else {
				//loginResponse.Openapi = rms.Openapi.copy(loginResponse.Roles)
				loginResponse.Openapi = rms.Openapi
			}

			token := jwt.New(jwt.SigningMethodHS256)
			token.Claims = &RufsClaims{&jwt.StandardClaims{ExpiresAt: time.Now().Add(time.Minute * 60 * 8).Unix()}, loginResponse.TokenPayload}
			jwtSecret := os.Getenv("RUFS_JWT_SECRET")

			if jwtSecret == "" {
				jwtSecret = "123456"
			}

			loginResponse.JwtHeader, err = token.SignedString([]byte(jwtSecret))
			return ResponseOk(loginResponse)
		} else {
			return ResponseUnauthorized(fmt.Sprint(err))
		}
	} else {
		rf, err := RequestFilterInitialize(req, rms)

		if err != nil {
			return ResponseBadRequest(fmt.Sprintf("[RufsMicroService.OnRequest] : %s", err))
		}

		if access, err := rf.CheckAuthorization(req); err != nil {
			return ResponseBadRequest(fmt.Sprintf("[RufsMicroService.OnRequest.CheckAuthorization] : %s", err))
		} else if !access {
			return ResponseUnauthorized("Explicit Unauthorized")
		}

		return rf.ProcessRequest()
	}
}

func (rms *RufsMicroService) OnWsMessageFromClient(connection *websocket.Conn, tokenString string) {
	token, err := jwt.ParseWithClaims(tokenString, &RufsClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Don't forget to validate the alg is what you expect:
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		jwtSecret := os.Getenv("RUFS_JWT_SECRET")

		if jwtSecret == "" {
			jwtSecret = "123456"
		}

		hmacSampleSecret := []byte(jwtSecret)
		return hmacSampleSecret, nil
	})

	if claims, ok := token.Claims.(*RufsClaims); ok && token.Valid {
		rms.wsServerConnections[tokenString] = connection
		rms.WsServerConnectionsTokens[tokenString] = claims
		log.Printf("[MicroServiceServer.onWsMessageFromClient] Ok")
	} else {
		fmt.Println(err)
	}
}

func UtilsShowJsonUnmarshalError(str string, err error) {
	lineAndCharacter := func(input string, offset int) (line int, character int, err error) {
		lf := rune(0x0A)

		if offset > len(input) || offset < 0 {
			return 0, 0, fmt.Errorf("Couldn't find offset %d within the input.", offset)
		}

		// Humans tend to count from 1.
		line = 1

		for i, b := range input {
			if b == lf {
				line++
				character = 0
			}
			character++
			if i == offset {
				break
			}
		}

		return line, character, nil
	}

	if jsonError, ok := err.(*json.SyntaxError); ok {
		line, character, lcErr := lineAndCharacter(str, int(jsonError.Offset))
		fmt.Fprintf(os.Stderr, "Cannot parse JSON schema due to a syntax error at line %d, character %d: %v\n", line, character, jsonError.Error())

		if lcErr != nil {
			fmt.Fprintf(os.Stderr, "Couldn't find the line and character position of the error due to error %v\n", lcErr)
		}
	} else if jsonError, ok := err.(*json.InvalidUnmarshalError); ok {
		fmt.Fprintf(os.Stderr, "Cannot parse JSON schema due to a InvalidUnmarshalError : %v\n", jsonError.Error())
	}
}

func (s *RufsMicroService) loadOpenAPI() error {
	if s.Params.OpenapiFileName == "" {
		s.Params.OpenapiFileName = fmt.Sprintf("openapi-%s.json", s.Params.AppName)
	}

	if cwd, err := os.Getwd(); err == nil {
		fmt.Printf("[MicroServiceServer.load_open_api(%s/%s)]\n",
			cwd, s.Params.OpenapiFileName)
	} else {
		fmt.Printf("[MicroServiceServer.load_open_api(unknown/%s)]\n",
			s.Params.OpenapiFileName)
	}

	file, err := os.Open(s.Params.OpenapiFileName)
	if err != nil {
		if os.IsNotExist(err) {
			s.Openapi = &OpenApi{}
		} else {
			return fmt.Errorf("failed to open OpenAPI file: %w", err)
		}
	} else {
		defer file.Close()

		if decodeErr := json.NewDecoder(file).Decode(&s.Openapi); decodeErr != nil {
			return fmt.Errorf("failed to decode OpenAPI JSON: %w", decodeErr)
		}
	}

	s.Openapi.Create("jwt")

	return nil
}

func Connect(dbUri *string, migrationPath *string, params *RufsParams) (*RufsMicroService, error) {
	createRufsTables := func(rms *RufsMicroService, openapiRufs *OpenApi) error {
		for _, name := range []string{"rufsGroupOwner", "rufsUser", "rufsGroup", "rufsGroupUser"} {
			if _, ok := rms.Openapi.Components.Schemas[name]; !ok {
				schema := openapiRufs.Components.Schemas[name]

				if _, err := rms.EntityManager.CreateTable(openapiRufs, name, schema); err != nil {
					return err
				}
			}
		}

		if response, _ := rms.EntityManager.FindOne(openapiRufs, "rufsGroupOwner", map[string]any{"name": "ADMIN"}); response == nil {
			if _, err := rms.EntityManager.Insert(openapiRufs, "rufsGroupOwner", defaultGroupOwnerAdmin); err != nil {
				return err
			}
		}

		if response, _ := rms.EntityManager.FindOne(openapiRufs, "rufsUser", map[string]any{"name": "admin"}); response == nil {
			if _, err := rms.EntityManager.Insert(openapiRufs, "rufsUser", defaultUserAdmin); err != nil {
				return err
			}
		}

		return nil
	}

	execMigrations := func(rms *RufsMicroService, migrationPath *string) error {
		getVersion := func(name string) (int, error) {
			regExp := regexp.MustCompile(`(\d{1,3})\.(\d{1,3})\.(\d{1,3})`)
			regExpResult := regExp.FindStringSubmatch(name)

			if len(regExpResult) != 4 {
				return 0, fmt.Errorf(`Missing valid version in name %s`, name)
			}

			version, _ := strconv.Atoi(fmt.Sprintf(`%03s%03s%03s`, regExpResult[1], regExpResult[2], regExpResult[3]))
			return version, nil
		}

		migrate := func(migrationPath *string, fileName string) error {
			file, err := os.Open(filepath.Join(*migrationPath, fileName)) //`${this.config.migrationPath}/${fileName}`, "utf8"

			if err != nil {
				return err
			}

			defer file.Close()
			fileData, err := io.ReadAll(file)

			if err != nil {
				return err
			}

			text := string(fileData)
			list := strings.Split(text, "--split")

			for _, sql := range list {
				_, err := rms.EntityManager.client.Exec(sql)

				if err != nil {
					return err
				}
			}

			newVersion, err := getVersion(fileName)

			if err != nil {
				return err
			}

			rms.Openapi.Info.Version = fmt.Sprintf(`%d.%d.%d`, ((newVersion/1000)/1000)%1000, (newVersion/1000)%1000, newVersion%1000)
			return err
		}

		oldVersion, err := getVersion(rms.Openapi.Info.Version)

		if err != nil {
			return err
		}

		files, err := os.ReadDir(*migrationPath)

		if err != nil {
			return err
		}

		list := []string{}

		for _, fileInfo := range files {
			version, err := getVersion(fileInfo.Name())

			if err != nil {
				return err
			}

			if version > oldVersion {
				list = append(list, fileInfo.Name())
			}
		}

		sort.Slice(list, func(i, j int) bool {
			versionI, _ := getVersion(list[i])
			versionJ, _ := getVersion(list[j])
			return versionI < versionJ
		})

		for _, fileName := range list {
			if err := migrate(migrationPath, fileName); err != nil {
				return err
			}
		}

		return rms.EntityManager.UpdateOpenApi(rms.Openapi, FillOpenApiOptions{requestBodyContentType: rms.Params.RequestBodyContentType})
	}

	if err := json.Unmarshal([]byte(defaultGroupOwnerAdminStr), &defaultGroupOwnerAdmin); err != nil {
		UtilsShowJsonUnmarshalError(defaultGroupOwnerAdminStr, err)
		return nil, err
	}

	if err := json.Unmarshal([]byte(defaultUserAdminStr), &defaultUserAdmin); err != nil {
		UtilsShowJsonUnmarshalError(defaultUserAdminStr, err)
		return nil, err
	}

	rms := &RufsMicroService{Params: params}
	rms.WsServerConnectionsTokens = make(map[string]*RufsClaims)
	rms.wsServerConnections = make(map[string]*websocket.Conn)

	if rms.Params.AppName == "" {
		rms.Params.AppName = "base"
	}

	rms.EntityManager = &DbClientSql{}
	// TODO : load from ENV
	rms.EntityManager.dbConfig = &DbConfig{user: "development", password: "123456", database: "iso8583router"}

	if err := rms.loadOpenAPI(); err != nil {
		return nil, err
	}

	if err := rms.EntityManager.Connect(*dbUri); err != nil {
		return nil, err
	}

	openapiRufs := &OpenApi{}

	if err := json.Unmarshal([]byte(rufsMicroServiceOpenApiStr), openapiRufs); err != nil {
		UtilsShowJsonUnmarshalError(rufsMicroServiceOpenApiStr, err)
		return nil, err
	}

	if err := createRufsTables(rms, openapiRufs); err != nil {
		return nil, err
	}

	if err := execMigrations(rms, migrationPath); err != nil {
		return nil, err
	}

	if err := rms.EntityManager.UpdateOpenApi(rms.Openapi, FillOpenApiOptions{requestBodyContentType: rms.Params.RequestBodyContentType}); err != nil {
		return nil, err
	}

	rms.Openapi.FillOpenApi(FillOpenApiOptions{schemas: openapiRufs.Components.Schemas, requestBodyContentType: rms.Params.RequestBodyContentType, security: map[string][]string{"jwt": {}}})

	err := rms.StoreOpenApi("")
	return rms, err
}

var rufsMicroServiceOpenApiStr string = `{
	"components": {
		"schemas": {
			"rufsGroupOwner": {
				"properties": {
					"id":   {"type": "integer", "x-identityGeneration": "BY DEFAULT"},
					"name": {"nullable": false, "unique": true}
				},
				"x-primaryKeys": ["id"]
			},
			"rufsUser": {
				"properties": {
					"id":             {"type": "integer", "x-identityGeneration": "BY DEFAULT"},
					"rufsGroupOwner": {"type": "integer", "nullable": false, "$ref": "#/components/schemas/rufsGroupOwner"},
					"name":           {"maxLength": 32, "nullable": false, "unique": true},
					"password":       {"nullable": false},
					"path":           {},
					"roles":          {"type": "array", "items": {"properties": {"name": {"type": "string"}, "mask": {"type": "integer"}}}},
					"routes":         {"type": "array", "items": {"properties": {"path": {"type": "string"}, "controller": {"type": "string"}, "templateUrl": {"type": "string"}}}},
					"menu":           {"type": "object", "properties": {"menu": {"type": "string"}, "label": {"type": "string"}, "path": {"type": "string"}}}
				},
				"x-primaryKeys": ["id"],
				"x-uniqueKeys":  {}
			},
			"rufsGroup": {
				"properties": {
					"id":   {"type": "integer", "x-identityGeneration": "BY DEFAULT"},
					"name": {"nullable": false, "unique": true}
				},
				"x-primaryKeys": ["id"]
			},
			"rufsGroupUser": {
				"properties": {
					"rufsUser":  {"type": "integer", "nullable": false, "$ref": "#/components/schemas/rufsUser"},
					"rufsGroup": {"type": "integer", "nullable": false, "$ref": "#/components/schemas/rufsGroup"}
				},
				"x-primaryKeys": ["rufsUser", "rufsGroup"],
				"x-uniqueKeys":  {}
			}
		}
	}
}
`
var defaultGroupOwnerAdminStr string = `{"name": "admin"}`
var defaultGroupOwnerAdmin map[string]any = map[string]any{}

var defaultUserAdminStr string = `{
		"name": "admin",
		"rufsGroupOwner": 1,
		"password": "21232f297a57a5a743894a0e4a801fc3",
		"path": "rufs_user/search",
		"menu": {},
		"roles": [
			{
				"mask": 31,
				"path": "/rufs_group_owner"
			},
			{
				"mask": 31,
				"path": "/rufs_user"
			},
			{
				"mask": 31,
				"path": "/rufs_group"
			},
			{
				"mask": 31,
				"path": "/rufs_group_user"
			}
		],
		"routes": [
			{
				"controller": "OpenApiOperationObjectController",
				"path": "/app/rufs_service/:action"
			},
			{
				"controller": "UserController",
				"path": "/app/rufs_user/:action"
			}
		]
	}`
var defaultUserAdmin map[string]any = map[string]any{}

func BuildDBURI(host, port, user, password, database, schema *string) string {
	getValue := func(key string, value *string, def string) string {
		if envVal, ok := os.LookupEnv(key); ok {
			return envVal
		}
		if value != nil {
			return *value
		}
		return def
	}

	hostName := getValue("PGHOST", host, "localhost")
	portNum := getValue("PGPORT", port, "5432")
	userName := getValue("PGUSER", user, "development")
	passWord := getValue("PGPASSWORD", password, "123456")

	var dbName string
	if database != nil {
		dbName = *database
	} else {
		dbName = getValue("PGDATABASE", database, "rufs_base")
	}

	var options string
	if schema != nil {
		options = "?options=-c%20search_path=" + *schema
	} else {
		options = ""
	}

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s%s",
		userName, passWord, hostName, portNum, dbName, options,
	)
}

type Response struct {
	StatusCode  int
	ContentType string
	Body        []byte
}

func ResponseCreate(body []byte, status int) Response {
	resp := Response{}
	resp.StatusCode = status
	resp.Body = body

	if status == 200 {
		resp.ContentType = "application/json"
	} else {
		resp.ContentType = "text"
	}

	//log.Printf("[ResponseCreate] : body = %s", string(body))
	return resp
}

func ResponseOk[T any](obj T) Response {
	status := http.StatusOK
	buffer := &bytes.Buffer{}
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(obj)

	if err != nil {
		return ResponseCreate([]byte(fmt.Sprint(err)), 500)
	}

	return ResponseCreate(buffer.Bytes(), status)
}

func ResponseUnauthorized(msg string) Response {
	return ResponseCreate([]byte(msg), 401)
}

func ResponseBadRequest(msg string) Response {
	return ResponseCreate([]byte(msg), 400)
}

func ResponseInternalServerError(msg string) Response {
	return ResponseCreate([]byte(msg), 500)
}

func (mss *RufsMicroService) StoreOpenApi(fileName string) (err error) {
	if fileName == "" {
		fileName = fmt.Sprintf("openapi-%s.json", mss.Params.AppName)
	}

	if data, err := json.MarshalIndent(mss.Openapi, "", "\t"); err != nil {
		log.Fatalf("[FileDbAdapterStore] : failt to marshal list before wrinting file %s : %s", fileName, err)
	} else if err = ioutil.WriteFile(fileName, data, fs.ModePerm); err != nil {
		log.Fatalf("[FileDbAdapterStore] : failt to write file %s : %s", fileName, err)
	}

	return err
}
