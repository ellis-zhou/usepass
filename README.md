## Usepass

### install
```bash
go install github.com/ellis-zhou/usepass
```

### cmd usage
```bash
usepass -h
```

### for ssh
```bash
usepass --password 12345 ssh root@localhost -p 22 "whoami"
```
#### `password`=`12345`
#### `destination`=`root@localhost`
#### `port`=`22`
#### `execute`=`whoami`

### for scp
```bash
usepass --password 12345 scp d:/a.text root@localhost:/usr/local/ -p 22 
```
#### `password`=`12345`
#### `source`=`d:/a.text`
#### `target`=`root@localhost:/usr/local/`
#### `port`=`22`
