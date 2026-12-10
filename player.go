package main

import(
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
)

type Player struct{
	Hp int
	X float32
	Y float32
	Textura rl.Texture2D
	Velocidade float32
	tiros []tiro
}
func (p Player) Desenhar_Jogador(){
	rl.DrawTextureEx(p.Textura,rl.Vector2{X: p.X,Y: p.Y},0,2,rl.White)
}
func (p *Player) Tiro(i *Inimigo)tiro{
	return tiro{rl.Rectangle{X: p.X,Y: p.Y,Width: 10,Height: 10},i,true,0}
}
type tiro struct{
	r rl.Rectangle
	i *Inimigo
	vivo bool
	tempo int
}
func (p *Player) Desenhar_tiro(i int,tempo int){
	const Tempo_Respawn=300
	if p.tiros[i].vivo{
		Angulo:= GetAngle(float64(p.tiros[i].r.X)-float64(p.tiros[i].i.X),float64(p.tiros[i].i.Y)-float64(p.tiros[i].r.Y))
		rl.DrawRectanglePro(p.tiros[i].r,rl.Vector2{X: p.tiros[i].r.Width/2,Y: p.tiros[i].r.Height/2},float32(Angulo),rl.Red)
		p.tiros[i].r.X-=float32(math.Cos(Angulo*rl.Deg2rad))*3
		p.tiros[i].r.Y+=float32(math.Sin(Angulo*rl.Deg2rad))*3
		if rl.CheckCollisionRecs(p.tiros[i].r,rl.Rectangle{X: float32(p.tiros[i].i.X),Y: float32(p.tiros[i].i.Y),Width: 30,Height: 30}){
			
			p.tiros[i].vivo=false
			p.tiros[i].tempo=tempo%Tempo_Respawn
			p.tiros[i].i.Respawn()
			
		}
	}else if tempo%Tempo_Respawn==p.tiros[i].tempo{
		p.tiros[i]= p.Tiro(p.tiros[i].i)
	}
}