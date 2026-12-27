// Package timer handles in-memory break timers.
package timer

import (
	"fmt"
	"log"
	"sync"
	"time"

	"crabot/timestamp"

	"github.com/bwmarrin/discordgo"
)

const maxMinutes = 24 * 60

var minMinutes = 1.0
var Command = &discordgo.ApplicationCommand{
	Name:        "timer",
	Description: "Set a break timer and get a reminder in this channel",
	Options: []*discordgo.ApplicationCommandOption{{
		Type:        discordgo.ApplicationCommandOptionInteger,
		Name:        "minutes",
		Description: "Length of the break in minutes (1–1440)",
		Required:    true,
		MinValue:    &minMinutes,
		MaxValue:    maxMinutes,
	}},
}

// Limit pending reminders to one per person in each channel.
type timerKey struct{ channel, user string }

var active sync.Map

func Handle(s *discordgo.Session, i *discordgo.InteractionCreate) {
	reply := func(text string, flags discordgo.MessageFlags) bool {
		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Content: text, Flags: flags},
		})
		if err != nil {
			log.Println("[ERROR]: Could not respond to timer command")
		}
		return err == nil
	}

	var minutes int64
	if opt := i.ApplicationCommandData().GetOption("minutes"); opt != nil && opt.Type == discordgo.ApplicationCommandOptionInteger {
		minutes = opt.IntValue()
	}
	if minutes < 1 || minutes > maxMinutes {
		reply("Choose between 1 and 1440 minutes.", discordgo.MessageFlagsEphemeral)
		return
	}

	user := i.User
	if i.Member != nil {
		user = i.Member.User
	}
	if user == nil || i.ChannelID == "" {
		reply("I couldn't identify who to remind or where.", discordgo.MessageFlagsEphemeral)
		return
	}
	if i.GuildID != "" && !canSend(s, i) {
		reply("I need permission to send reminders here.", discordgo.MessageFlagsEphemeral)
		return
	}

	key := timerKey{i.ChannelID, user.ID}
	if _, busy := active.LoadOrStore(key, struct{}{}); busy {
		reply("You already have a timer running here.", discordgo.MessageFlagsEphemeral)
		return
	}
	end := time.Now().Add(time.Duration(minutes) * time.Minute)
	if !reply("Your timer ends "+timestamp.UnixRelativeTime(end.Unix())+".", 0) {
		active.Delete(key)
		return
	}

	// A long timer can outlive the interaction token. Send a regular channel message.
	time.AfterFunc(time.Until(end), func() {
		defer active.Delete(key)
		_, err := s.ChannelMessageSendComplex(key.channel, &discordgo.MessageSend{
			Content:         fmt.Sprintf("<@%s> Your timer is up!", key.user),
			AllowedMentions: &discordgo.MessageAllowedMentions{Users: []string{key.user}},
		})
		if err != nil {
			log.Printf("[ERROR]: Could not send timer reminder: %v", err)
		}
	})
}

func canSend(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	perm := int64(discordgo.PermissionSendMessages | discordgo.PermissionSendMessagesInThreads)
	if channel, err := s.State.Channel(i.ChannelID); err == nil {
		perm = discordgo.PermissionSendMessages
		if channel.IsThread() {
			perm = discordgo.PermissionSendMessagesInThreads
		}
	}
	return i.AppPermissions&perm != 0
}
