package timer

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bwmarrin/discordgo"
)

type transport func(*http.Request) (*http.Response, error)

func (send transport) RoundTrip(req *http.Request) (*http.Response, error) {
	return send(req)
}

func interaction(minutes float64) *discordgo.InteractionCreate {
	return &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		ID: "1", ChannelID: "2", GuildID: "3", AppPermissions: discordgo.PermissionSendMessages,
		Member: &discordgo.Member{User: &discordgo.User{ID: "4"}},
		Type:   discordgo.InteractionApplicationCommand,
		Data: discordgo.ApplicationCommandInteractionData{
			Name: "timer",
			Options: []*discordgo.ApplicationCommandInteractionDataOption{{
				Name: "minutes", Type: discordgo.ApplicationCommandOptionInteger, Value: minutes,
			}},
		},
	}}
}

func TestTimer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, err := discordgo.New("Bot test")
		if err != nil {
			t.Fatal(err)
		}
		var replies []discordgo.InteractionResponse
		var reminders []discordgo.MessageSend
		var sentAt time.Time
		s.Client.Transport = transport(func(req *http.Request) (*http.Response, error) {
			defer req.Body.Close()
			if strings.HasSuffix(req.URL.Path, "/channels/2/messages") {
				var msg discordgo.MessageSend
				if err := json.NewDecoder(req.Body).Decode(&msg); err != nil {
					t.Error(err)
				}
				sentAt = time.Now()
				reminders = append(reminders, msg)
			} else {
				var reply discordgo.InteractionResponse
				if err := json.NewDecoder(req.Body).Decode(&reply); err != nil {
					t.Error(err)
				}
				replies = append(replies, reply)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}"))}, nil
		})

		end := time.Now().Add(20 * time.Minute)
		Handle(s, interaction(20))
		Handle(s, interaction(1)) // A duplicate must not schedule another reminder.
		if len(replies) != 2 || !strings.Contains(replies[0].Data.Content, fmt.Sprintf("<t:%d:R>", end.Unix())) ||
			replies[1].Data.Flags != discordgo.MessageFlagsEphemeral {
			t.Fatalf("unexpected timer responses: %+v", replies)
		}
		time.Sleep(21 * time.Minute)
		synctest.Wait()
		if !sentAt.Equal(end) {
			t.Errorf("reminder sent at %v, expected %v", sentAt, end)
		}
		if len(reminders) != 1 || !strings.Contains(reminders[0].Content, "<@4>") {
			t.Fatalf("expected one reminder for the caller, got %+v", reminders)
		}
		if a := reminders[0].AllowedMentions; a == nil || len(a.Users) != 1 || a.Users[0] != "4" {
			t.Fatal("only the caller should be mentioned")
		}
		if _, found := active.Load(timerKey{"2", "4"}); found {
			t.Fatal("completed timer still active")
		}

		Handle(s, interaction(0))
		Handle(s, interaction(maxMinutes+1))
		denied := interaction(1)
		denied.AppPermissions = 0
		Handle(s, denied)
		time.Sleep(25 * time.Hour)
		synctest.Wait()
		if len(replies) != 5 || len(reminders) != 1 {
			t.Fatal("invalid timers should receive a response without scheduling a reminder")
		}
	})
}
