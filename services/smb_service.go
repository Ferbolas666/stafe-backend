package services

import (
	"fmt"
	"io/ioutil"
	"net"
	"os"

	"github.com/hirochachacha/go-smb2"
)

// Configuração de conexão SMB
type SMBConfig struct {
	Host     string // IP ou hostname
	Port     string // ex: "445"
	User     string
	Password string
	Domain   string
	Share    string // nome do compartilhamento
}

// Conecta no SMB e retorna o share, sessão e conexão
func Connect(config SMBConfig) (*smb2.Share, *smb2.Session, net.Conn, error) {
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%s", config.Host, config.Port))
	if err != nil {
		return nil, nil, nil, err
	}

	d := &smb2.Dialer{
		Initiator: &smb2.NTLMInitiator{
			User:     config.User,
			Password: config.Password,
			Domain:   config.Domain,
		},
	}

	session, err := d.Dial(conn)
	if err != nil {
		conn.Close()
		return nil, nil, nil, err
	}

	share, err := session.Mount(config.Share)
	if err != nil {
		session.Logoff()
		conn.Close()
		return nil, nil, nil, err
	}

	return share, session, conn, nil
}

// Lista arquivos de uma pasta no SMB
func ListFiles(config SMBConfig, folder string) ([]string, error) {
	share, session, conn, err := Connect(config)
	if err != nil {
		return nil, err
	}
	defer share.Umount()
	defer session.Logoff()
	defer conn.Close()

	files, err := share.ReadDir(folder)
	if err != nil {
		return nil, err
	}

	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	return names, nil
}

// Lê um arquivo do SMB
func ReadFile(config SMBConfig, path string) ([]byte, error) {
	share, session, conn, err := Connect(config)
	if err != nil {
		return nil, err
	}
	defer share.Umount()
	defer session.Logoff()
	defer conn.Close()

	f, err := share.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return ioutil.ReadAll(f)
}

// Escreve/Cria um arquivo no SMB
func WriteFile(config SMBConfig, path string, data []byte) error {
	share, session, conn, err := Connect(config)
	if err != nil {
		return err
	}
	defer share.Umount()
	defer session.Logoff()
	defer conn.Close()

	f, err := share.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(data)
	return err
}

// Faz upload de arquivo local para SMB
func UploadFile(config SMBConfig, localPath, remotePath string) error {
	data, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	return WriteFile(config, remotePath, data)
}
