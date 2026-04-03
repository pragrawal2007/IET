package main

import (
	"fmt"
	"math/rand"
)

type deck struct {
}

type player struct {
	points    int
	card_list []card
}

type card_draw interface {
	draw()
	scorer()
}

type score_calculator interface {
	add_dealer()
	add_player()
}

type card struct {
	card_family string
	card_face   string
	card_point  int
}

func (p player) tell() {
	fmt.Println("\nCARDS IN YOUR HAND ARE: ")
	for i := 0; i <= len(p.card_list)-1; i++ {
		fmt.Print("\n")
		fmt.Print(p.card_list[i].card_face)
		fmt.Print(" of ")
		fmt.Print(p.card_list[i].card_family)
		fmt.Print("\n")
	}

	fmt.Print("\nSCORE OF PLAYER IS ", p.points, "\n")
}

func (d player) tell_d() {

	fmt.Print("\nDealers card were\n")
	for i := 0; i <= len(d.card_list)-1; i++ {
		fmt.Print("\n")
		fmt.Print(d.card_list[i].card_face)
		fmt.Print(" of ")
		fmt.Print(d.card_list[i].card_family)
		fmt.Print("\n")
	}

	fmt.Print("\nThe score of the dealer is : ", d.points, "\n")
}

// This func will return a object pointer having data of card entered as a number
func make_card(a int) *card {
	b := a - ((a-1)/13)*13
	c := &card{}

	//inside switch we find family of card
	switch (a - 1) / 13 {
	case 0:
		// heart
		c.card_family = "heart"

	case 1:
		// diamond
		c.card_family = "diamond"

	case 2:
		// club
		c.card_family = "club"

	case 3:
		// spade
		c.card_family = "spade"

	}

	if b >= 2 && b <= 10 {
		c.card_point = b
		c.card_face = fmt.Sprintf("%d", b)
	} else if b > 10 {
		c.card_point = 10
		switch b {
		case 11:
			c.card_face = "J"

		case 12:
			c.card_face = "Q"
		case 13:
			c.card_face = "K"
		}
	} else if b == 1 {
		c.card_point = 11
		c.card_face = "A"
	}

	return c

}

func (p *player) draw(card_code int) {

	fmt.Print("DRAWING YOUR CARD\n")
	new_card := *make_card(card_code)
	p.card_list = append(p.card_list, new_card)
	if new_card.card_face == "A" {
		if 21-p.points < 10 {
			new_card.card_point = 1
		}
	}

	p.points += new_card.card_point
	p.tell()

}

func (d *player) draw_d(card_code int) {

	new_card := *make_card(card_code)
	d.card_list = append(d.card_list, new_card)
	if new_card.card_face == "A" {
		if 21-d.points < 10 {
			new_card.card_point = 1
		}
	}

	d.points += new_card.card_point

}
func stand() {

	fmt.Print("\n******Player taking a stand*******\n")

}

func main() {
	fmt.Println("\nWELCOME TO SATTA BAZAAR LAS VEGAS MF")
	// arr := [4]int{1, 2, 3, 4}
	// 1 heart
	// 2 diamond
	// 3 club
	// 4 spade
	a := make([]int, 52)
	for h := 0; h < 52; h++ {
		a[h] = h + 1
	}

	rand.Shuffle(len(a), func(i, j int) {
		a[i], a[j] = a[j], a[i]
	})
	p := player{}
	d := player{} //dealer given same object as player for efficiency
	p.points = 0
	d.points = 0

	fmt.Print("\n---CARDS ARE NOW SHUFFLED---\n")

	p.card_list = append(p.card_list, *make_card(a[0]))
	d.card_list = append(d.card_list, *make_card(a[1]))
	p.points += p.card_list[0].card_point
	d.points += d.card_list[0].card_point

	p.card_list = append(p.card_list, *make_card(a[2]))
	d.card_list = append(d.card_list, *make_card(a[3]))

	if p.card_list[1].card_face == "A" {
		if 21-p.points < 10 {
			p.card_list[1].card_point = 1
		}
	}

	if d.card_list[1].card_face == "A" {
		if 21-d.points < 10 {
			d.card_list[1].card_point = 1
		}
	}

	p.points += p.card_list[1].card_point
	d.points += d.card_list[1].card_point

	fmt.Print("\nFirst card of dealer is ", d.card_list[0].card_face, " of ", d.card_list[0].card_family, "\n")
	p.tell()
	var x string
	collapse := false
	var turns int = 4
	busted_p := false
	busted_d := false

	for !collapse {
		if p.points > 21 {
			fmt.Print("\n****BUSTED****\n")
			collapse = true
			busted_p = true
		} else {
			fmt.Println("\n<<<---TO DRAW A CARD INPUT d--->>>")
			fmt.Println("\n<<<---TO STAND INPUT s--->>>")
			fmt.Scan(&x)
			if x == "s" {
				stand()

				collapse = true

			} else {
				p.draw(a[turns])

				turns += 2

			}

		}

	}

	if busted_p {
		fmt.Print("\nDealer wins\n")
	} else if busted_d {
		fmt.Print("\nDealer busted Player wins\n")
	} else {
		if d.points < 17 {
			fmt.Print("\nDealer score is less than 17, he will keep drawing until he reach 17")
			i := turns + 1
			for d.points < 17 {
				d.draw_d(i)
				i++
			}
			d.tell_d()

		}
		if d.points > 21 {
			fmt.Print("\nDealer busted Player wins\n")
		} else if p.points < d.points {
			d.tell_d()
			p.tell()
			fmt.Print("\nDealer wins\n")
		} else if d.points < p.points {
			d.tell_d()
			p.tell()
			fmt.Print("\nPlayer wins\n")
		} else if d.points == p.points {
			d.tell_d()
			p.tell()
			fmt.Print("\nTIE\n")
		}

	}
}
