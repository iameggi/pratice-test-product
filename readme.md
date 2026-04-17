# Practice Test Product (TEST) - Backend Service Product case

### Start the Services

#### Disini auto trigered migrate table awal


```bash
make setup
```

```bash
make up
```

<!-- #### Install wire

```bash
make wire
``` -->


<!-- ### Buat mock untuk unit test

```bash
make mock
``` -->


#### Kemudian seed ke databse

```bash
make seed
```


### App logs

```bash
make logs
```

### Stop

```bash
make down
```

### Database Migrations
#### Create new migration:

```bash
make migrate-create
```
(enter name migrated file)


### Run migrations manually:

```bash
make migrate-up
```

### Rollback last migration:

```bash
make migrate-down
```

### Wire

```bash
go run github.com/google/wire/cmd/wire@latest ./app    
```

### Unit test

```bash
make test
```