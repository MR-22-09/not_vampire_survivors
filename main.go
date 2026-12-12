package main

import (
	"math"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(1000, 1000, "Not vampiring survivors")
	rl.SetTargetFPS(60)
	var tempo int
	
	var jogador Player
	jogador.I=[]Inimigo{}
	jogador.I = append(jogador.I,Inimigo{Jogador: &jogador})
	jogador.I = append(jogador.I,Inimigo{Jogador: &jogador})
	jogador.I[0].Respawn()
	jogador.I[1].Respawn()
	jogador.Velocidade = 5
	jogador.Textura = rl.LoadTexture("img/player.png")
	jogador.X, jogador.Y = 468, 468
	jogador.Tiro_Textura=rl.LoadTexture("img/tiro.png")
	
	jogador.tiros = append(jogador.tiros,jogador.Tiro(&jogador.I))
	jogador.tiros = append(jogador.tiros,jogador.Tiro(&jogador.I))

	for !rl.WindowShouldClose() {
		tempo+=1
		Mover_Jogador(&jogador)
		if tempo%600==0{
			jogador.I = append(jogador.I,Inimigo{Jogador: &jogador})
			jogador.I[len(jogador.I)-1].Respawn()
		}
		rl.BeginDrawing()
			rl.ClearBackground(rl.Black)
			for i:= range jogador.I{
				jogador.I[i].Desenhar_Inimigo()
			}
			jogador.Desenhar_tiro(0,tempo)
			jogador.Desenhar_tiro(1,tempo)
			jogador.Desenhar_Jogador()
		rl.EndDrawing()
	}

}
func Mover_Jogador(jogador *Player) {
	if rl.IsKeyDown(rl.KeyW) && rl.IsKeyDown(rl.KeyA) {
		jogador.Y -= jogador.Velocidade * float32(math.Sin(math.Pi/4))
		jogador.X -= jogador.Velocidade * float32(math.Cos(math.Pi/4))
	} else if rl.IsKeyDown(rl.KeyW) && rl.IsKeyDown(rl.KeyD) {
		jogador.Y -= jogador.Velocidade * float32(math.Sin(math.Pi/4))
		jogador.X += jogador.Velocidade * float32(math.Cos(math.Pi/4))
	} else if rl.IsKeyDown(rl.KeyS) && rl.IsKeyDown(rl.KeyA) {
		jogador.Y += jogador.Velocidade * float32(math.Sin(math.Pi/4))
		jogador.X -= jogador.Velocidade * float32(math.Cos(math.Pi/4))
	} else if rl.IsKeyDown(rl.KeyS) && rl.IsKeyDown(rl.KeyD) {
		jogador.Y += jogador.Velocidade * float32(math.Sin(math.Pi/4))
		jogador.X += jogador.Velocidade * float32(math.Cos(math.Pi/4))
	} else if rl.IsKeyDown(rl.KeyW) {
		jogador.Y -= jogador.Velocidade
	} else if rl.IsKeyDown(rl.KeyS) {
		jogador.Y += jogador.Velocidade
	} else if rl.IsKeyDown(rl.KeyA) {
		jogador.X -= jogador.Velocidade
	} else if rl.IsKeyDown(rl.KeyD) {
		jogador.X += jogador.Velocidade
	}
}
func GetAngle(dx, dy float64) float64 {
	return math.Atan2(dy, dx) * (180 / math.Pi)
}
