# CSCI-541/641: Go
## Week 5 Pair Exercise: Packages

![Project Diagram](./gopher.png)

## 🎯 The Mission
You will work with a partner to develop, publish and test a set of publicly released
Go packages on your GitHub accounts.

## ⏱️ Time Estimate: ~45-50 minutes

---

## ❤️ Who will be your ~~partner~~ valentine?

Your ~~instructor~~ cupid matchmaker will decide.

1. Co-locate and decide who wants to be the *geographical guru* vs the *weather wonder*.
2. The geographical guru will be developing the package `geo-facade`.
3. The weather wonder will be developing the package `weather-facade`.

## 1. Getting started:  Make your own package

The first step is to create your own public GitHub repository and work on your
individual package.

### GitHub Repository

1. Log in to your GitHub account.
2. Click the `+` icon in the top right and select `New repository`.
3. Repository name:
   * Geographical guru: `geo-facade`
   * Weather wonder: `weather-facade`
4. Make sure the repository is set to `Public`.
5. Do not check `Add a README` or `Add a license`.\
6. Create repository.

## 2. Create your own Go project

1. Create your project with top level folder name:
   * **Geo**: `geo-facade`
   * **Weather**: `weather-facade`

2. We need to point your `go.mod` to your remote repository.

   * <span style="color:red">**Make sure you do not add the `.git` extension here**</span>
   * If it doesn't exist yet:
     * **Geo**: `go mod init github.com/YOUR-USERNAME/geo-facade`
     * **Weather**: `go mod init github.com/YOUR-USERNAME/weather-facade`
   * If it does exist you can either manually edit it or run the command:
      * **Geo**: `go mod edit -module  github.com/YOUR-USERNAME/geo-facade`
      * **Weather**: `go mod edit -module github.com/YOUR-USERNAME/weather-facade`
     * Make sure your `go.mod` looks good before proceeding:

        * **Geo**:
            ```
            module github.com/YOUR-USERNAME/geo-facade
      
            go 1.25
            ```

        * **Weather**:
            ```
            module github.com/YOUR-USERNAME/weather-facade
      
            go 1.25
            ```

##  3. First date

You will first independently implement, test, publish and tag your own
public package.

### 3.1 Understanding the packages

Both packages are simple *facades* to standard library packages that do the real work.

* `encoding/json`: translates raw JSON strings from web into Go structs,
e.g. *the language of love*.
* `net/http`: handles actual communication with the outside world.
* `time`: used for timestamping.

How your packages interact with the standard library:

* `geo-facade`: uses `net/http` to ask a server, "Where is this Zip code?" and 
   `encoding/json` to read the reply.
* `weather-facade`: uses `net/http `to ask a server, "What's the temp at these coordinates?" 
   and `encoding/json` to read that reply.

### 3.2 Provided code

The main program and tester are given to you already:

Here is a clean, plain-text representation of your directory structure to include in the write-up. This helps students visualize exactly where their files should live.
Plaintext

```
07-PairExercise/
├── README.md           # Your instructions
├── gopher.png          # Obligatory gopher
├── geo-facade/         # The Geographical Guru's workspace
│   ├── geo-facade.go      # API logic & structs
│   └── geo_test.go        # Verification tests
└── weather-facade/     # The Weather Wonder's workspace
├── weather.go             # API logic & structs
└── weather_test.go        # Verification tests
```

1. Copy your two source code files into the root of your project.
2. Run the tester, `go test -v`, to make sure everything is ok.

```
[GEO PACKAGE] Author: Student A | Loaded at: 14:14:59
=== RUN   TestGetCoords
--- PASS: TestGetCoords (0.04s)
=== RUN   TestZipCityMismatch
--- PASS: TestZipCityMismatch (0.02s)
=== RUN   TestInvalidZip
--- PASS: TestInvalidZip (0.02s)
PASS
ok      github.com/ssvcs/geo-facade     0.260s
```

```
[WEATHER PACKAGE] Author: MY-NAME | Loaded at: 14:17:50
=== RUN   TestGetTemp
    weather_test.go:25: Success! Current temp in Irondequoit is: -0.4°C
--- PASS: TestGetTemp (0.47s)
=== RUN   TestGetTemp_InvalidCoords
    weather_test.go:39: Correctly caught the error: API error: status 400
--- PASS: TestGetTemp_InvalidCoords (0.11s)
PASS
ok      github.com/ssvcs/weather-facade 0.791s
```

3. Change the facade code so it prints out your name.

### 3.3 Version control and publish

1. **Initialize**: `git init`
2. **Add**: `git add .`
3. **Commit**: `git commit -m "Initial release of facade"`
4. **Branch**: `git branch -M main`
5. **Link to remote**:
   * <span style="color:red">*Use GitHub setup note, you want the `.git` extension here*.</span>
   * `geo-facade`: `git remote add origin https://github.com/YOUR-USERNAME/geo-facade.git`
   * `weather-facade`: `git remote add origin https://github.com/YOUR-USERNAME/weather-facade.git`
6. **Push**: `git push -u origin main`

### 3.4 Semantic versioning

1. **Create**: `git tag v1.0.0`
2. **Push tag**: `git push origin v1.0.0`

### 3.5 Verifying accessibility
1. **Verify version**: `git ls-remote --tags origin`
2. **Public Website**:
     * <span style="color:red">*Do not panic if it does not come up immediately*.</span>
     * `geo-facade`: `https://pkg.go.dev/github.com/your-username/geo-facade`
    * `weather-facade`: `https://pkg.go.dev/github.com/your-username/weather-facade`


## 4. Marriage Proposal

You now come together in a group classroom to use your packages in unison.

1. One person creates the team by going to [https://classroom.github.com/a/2ga4cFLy](https://classroom.github.com/a/2ga4cFLy).
2. The other person joins the team.
3. Both people should clone the group assignment into a new project.
4. Modify `main.go` to reference your package imports correctly:

    ```
    "github.com/YOUR-USERNAME/geo-facade"
    "github.com/YOUR_USERNAME/weather-facade"
    ```

5. Resolve external packages: `go mod tidy`
6. Run the main and verify correctness: `go run .`
7. If there is time, add your hometown zip code to the program.
