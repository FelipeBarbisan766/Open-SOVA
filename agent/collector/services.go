package collector

// knownServices maps ports to the service that usually uses them. It is only a hint.
var knownServices = map[uint16]string{
	22:   "SSH",
	53:   "DNS",
	80:   "HTTP",
	139:  "Samba",
	443:  "HTTPS",
	445:  "Samba",
	1433: "SQL Server",
	3306: "MySQL",
	5432: "PostgreSQL",
}

func ProbableService(port uint16) string {
	if service, found := knownServices[port]; found {
		return service
	}
	return "unknown"
}
