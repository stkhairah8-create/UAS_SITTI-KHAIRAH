package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

const SIZE = 6
const WIN = 4

type Game struct {
	Board   [SIZE][SIZE]string `json:"board"`
	Current string             `json:"current"`
	Winner  string             `json:"winner"`
	Draw    bool               `json:"draw"`
	Message string             `json:"message"`
}

var game Game
var mu sync.Mutex

func resetGame() {
	game = Game{
		Current: "X",
		Message: "Giliran pemain X",
	}
}

// Memeriksa kemenangan
func cekMenang(row, col int, simbol string) bool {

	arah := [][2]int{
		{0, 1},
		{1, 0},
		{1, 1},
		{1, -1},
	}

	for _, a := range arah {

		jumlah := 1

		for _, arah := range []int{-1, 1} {

			for k := 1; k < WIN; k++ {

				r := row + k*a[0]*arah
				c := col + k*a[1]*arah

				if r < 0 || r >= SIZE ||
					c < 0 || c >= SIZE {
					break
				}

				if game.Board[r][c] == simbol {
					jumlah++
				} else {
					break
				}
			}
		}

		if jumlah >= WIN {
			return true
		}
	}

	return false
}

// Mengirim data permainan
func kirimData(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(game)
}

// Mengambil kondisi permainan
func stateHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	kirimData(w)
}

// Proses permainan
func moveHandler(w http.ResponseWriter, r *http.Request) {

	mu.Lock()
	defer mu.Unlock()

	var input struct {
		Row int `json:"row"`
		Col int `json:"col"`
	}

	err := json.NewDecoder(r.Body).Decode(&input)

	if err != nil {
		game.Message = "Input tidak valid!"
		kirimData(w)
		return
	}

	if game.Winner != "" || game.Draw {
		game.Message = "Permainan sudah selesai!"
		kirimData(w)
		return
	}

	row := input.Row
	col := input.Col

	if row < 0 || row >= SIZE ||
		col < 0 || col >= SIZE {
		game.Message = "Posisi tidak valid!"
		kirimData(w)
		return
	}

	if game.Board[row][col] != "" {
		game.Message = "Kotak sudah terisi!"
		kirimData(w)
		return
	}

	simbol := game.Current

	game.Board[row][col] = simbol

	// Memeriksa kemenangan
	if cekMenang(row, col, simbol) {
		game.Winner = simbol
		game.Message = "PEMAIN " + simbol + " MENANG!"
		kirimData(w)
		return
	}

	// Memeriksa papan penuh
	penuh := true

	for i := 0; i < SIZE; i++ {
		for j := 0; j < SIZE; j++ {
			if game.Board[i][j] == "" {
				penuh = false
			}
		}
	}

	if penuh {
		game.Draw = true
		game.Message = "PERMAINAN SERI!"
		kirimData(w)
		return
	}

	// Mengganti pemain
	if game.Current == "X" {
		game.Current = "O"
	} else {
		game.Current = "X"
	}

	game.Message = "Giliran pemain " + game.Current

	kirimData(w)
}

// Reset permainan
func resetHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	resetGame()
	kirimData(w)
}

// Tampilan permainan
const halaman = `
<!DOCTYPE html>
<html lang="id">

<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">

<title>Game Tic Tac Toe</title>

<style>

* {
    box-sizing: border-box;
}

body {
    font-family: Arial, sans-serif;
    background: #f1f5f9;
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 100vh;
    margin: 0;
}

.container {
    background: white;
    padding: 25px;
    border-radius: 15px;
    text-align: center;
    width: 95%;
    max-width: 520px;
    box-shadow: 0 5px 20px rgba(0,0,0,0.15);
}

h1 {
    color: #172554;
    margin-bottom: 10px;
}

.subtitle {
    color: #64748b;
    margin-bottom: 20px;
}

.status {
    background: #dbeafe;
    padding: 15px;
    border-radius: 8px;
    font-size: 20px;
    font-weight: bold;
    color: #1e40af;
    margin-bottom: 20px;
}

.board {
    display: grid;
    grid-template-columns: repeat(6, 1fr);
    width: 100%;
    aspect-ratio: 1 / 1;
    gap: 4px;
    background: #172554;
    border: 4px solid #172554;
    border-radius: 8px;
    padding: 4px;
}

.cell {
    background: #bae6fd;
    border: none;
    font-size: clamp(20px, 7vw, 42px);
    font-weight: bold;
    color: #172554;
    cursor: pointer;
    border-radius: 3px;
}

.cell:hover {
    background: #7dd3fc;
}

.cell.x {
    color: #dc2626;
}

.cell.o {
    color: #2563eb;
}

.cell:disabled {
    cursor: default;
}

button.reset {
    background: #2563eb;
    color: white;
    border: none;
    padding: 14px 30px;
    border-radius: 8px;
    font-size: 17px;
    font-weight: bold;
    margin-top: 22px;
    cursor: pointer;
}

button.reset:hover {
    background: #1d4ed8;
}

.footer {
    margin-top: 20px;
    color: #64748b;
    font-size: 13px;
}

</style>
</head>

<body>

<div class="container">

    <h1>TIC TAC TOE</h1>

    <p class="subtitle">
        Permainan X dan O - Papan 6 x 6
    </p>

    <div class="status" id="status">
        Giliran pemain X
    </div>

    <div class="board" id="board"></div>

    <button class="reset" onclick="resetGame()">
        ↻ Mulai Ulang
    </button>

    <div class="footer">
        Dapatkan 4 simbol berurutan untuk menang!
    </div>

</div>

<script>

const SIZE = 6;

async function ambilData() {

    const response = await fetch("/api/state");
    const data = await response.json();

    tampilkan(data);
}

function tampilkan(data) {

    const board = document.getElementById("board");

    board.innerHTML = "";

    for (let i = 0; i < SIZE; i++) {

        for (let j = 0; j < SIZE; j++) {

            const kotak = document.createElement("button");

            kotak.className = "cell";

            const simbol = data.board[i][j];

            kotak.textContent = simbol;

            if (simbol === "X") {
                kotak.classList.add("x");
            }

            if (simbol === "O") {
                kotak.classList.add("o");
            }

            kotak.disabled =
                simbol !== "" ||
                data.winner !== "" ||
                data.draw;

            kotak.onclick = function() {
                mainkan(i, j);
            };

            board.appendChild(kotak);
        }
    }

    document.getElementById("status").textContent =
        data.message;
}

async function mainkan(row, col) {

    const response = await fetch("/api/move", {

        method: "POST",

        headers: {
            "Content-Type": "application/json"
        },

        body: JSON.stringify({
            row: row,
            col: col
        })

    });

    const data = await response.json();

    tampilkan(data);
}

async function resetGame() {

    const response = await fetch("/api/reset", {
        method: "POST"
    });

    const data = await response.json();

    tampilkan(data);
}

ambilData();

</script>

</body>
</html>
`

func main() {

	resetGame()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, halaman)
	})

	http.HandleFunc("/api/state", stateHandler)
	http.HandleFunc("/api/move", moveHandler)
	http.HandleFunc("/api/reset", resetHandler)

	fmt.Println("================================")
	fmt.Println("       TIC TAC TOE GAME")
	fmt.Println("================================")
	fmt.Println("Server berjalan di:")
	fmt.Println("http://localhost:8080")
	fmt.Println("Tekan CTRL+C untuk berhenti")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Server error:", err)
	}
}