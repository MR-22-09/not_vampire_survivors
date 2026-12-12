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
	I []Inimigo
	Tiro_Textura rl.Texture2D
}
func (p Player) Desenhar_Jogador(){
	rl.DrawTextureEx(p.Textura,rl.Vector2{X: p.X,Y: p.Y},0,2,rl.White)
}
func (p *Player) Tiro(i *[]Inimigo)tiro{
	return tiro{rl.Rectangle{X: p.X+32,Y: p.Y+32,Width: 10,Height: 10},p.Get_Closest_Enemy(&p.I),true,0}
}
type tiro struct{
	r rl.Rectangle
	id int
	vivo bool
	tempo int
}
func (p *Player) Desenhar_tiro(i int,tempo int){
	const Tempo_Respawn=30
	if p.tiros[i].vivo{
		Angulo:= GetAngle(float64(p.tiros[i].r.X)-float64(p.I[p.tiros[i].id].X),float64(p.I[p.tiros[i].id].Y)-float64(p.tiros[i].r.Y))
		rl.DrawTextureEx(p.Tiro_Textura,rl.Vector2{X: p.tiros[i].r.X,Y: p.tiros[i].r.Y},float32(Angulo),2,rl.White)
		p.tiros[i].r.X-=float32(math.Cos(Angulo*rl.Deg2rad))*10
		p.tiros[i].r.Y+=float32(math.Sin(Angulo*rl.Deg2rad))*10
		if rl.CheckCollisionRecs(p.tiros[i].r,rl.Rectangle{X: float32(p.I[p.tiros[i].id].X),Y: float32(p.I[p.tiros[i].id].Y),Width: 30,Height: 30}){
			
			p.tiros[i].vivo=false
			p.tiros[i].tempo=tempo%Tempo_Respawn
			p.I[p.tiros[i].id].Respawn()
			
		}
	}else if tempo%Tempo_Respawn==p.tiros[i].tempo{
		p.tiros[i]= p.Tiro(&p.I)
	}
}
func(p Player) Get_Closest_Enemy(i *[]Inimigo)int{
	id:=0
	valor:=-1.0
	for indice,v := range *i{
		if v.Tracked==false{
			distancia:=math.Hypot(float64(p.X-v.X),float64(p.Y-v.Y))
			if valor==-1{
				valor=distancia
				id=indice
			}else{
				if distancia<valor{
					valor=distancia
					id=indice
				}
			}
		}
	}
	(*i)[id].Tracked=true
	return id
}