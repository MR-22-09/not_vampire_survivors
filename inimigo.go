package main

import(
	rl "github.com/gen2brain/raylib-go/raylib"
	"math/rand"
	"math"
)

type Inimigo struct{
	Hp int
	X float32
	Y float32
	Textura rl.Texture2D
	Velocidade float32
	Jogador *Player
	Tracked bool
}
func (i *Inimigo) Desenhar_Inimigo(){
	Angulo:= GetAngle(float64(i.Jogador.X)-float64(i.X),float64(i.Jogador.Y)-float64(i.Y))
	if !i.Tracked{
		rl.DrawRectangle(int32(i.X),int32(i.Y),30,30,rl.Blue)
	}else{
		rl.DrawRectangle(int32(i.X),int32(i.Y),30,30,rl.Green)
	}
	i.X+= float32(math.Cos(Angulo*rl.Deg2rad))*2                                                                                                                                                                                        
	i.Y+= float32(math.Sin(Angulo*rl.Deg2rad))*2
	if rl.CheckCollisionRecs(rl.Rectangle{X: i.Jogador.X, Y: i.Jogador.Y+5,Width: 40,Height: 40},rl.Rectangle{X: i.X, Y: i.Y, Width: 30, Height: 30}){
		i.Jogador.X,i.Jogador.Y=468,468
	}

}

func(i *Inimigo) Respawn(){
	aleatorio:=rand.Int31n(4)
	aleatorio2:=float32(rand.Int31n(1201)-100)
	switch aleatorio {
	case 0:
		i.X=-100
		i.Y=aleatorio2
	case 1:
		i.X=1100
		i.Y=aleatorio2
	case 2:
		i.Y=-100
		i.X=aleatorio2
	case 3:
		i.Y=1100
		i.X=aleatorio2
	}
	
	i.Tracked=false
}
