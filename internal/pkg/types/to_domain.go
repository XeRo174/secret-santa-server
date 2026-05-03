package types

// -- Пользователь

func UserModelToDomain(user UserModel) UserDomain {
	return UserDomain{
		Id:        user.ID,
		Name:      user.Name,
		Region:    RegionModelToDomain(user.Region),
		SteamLink: user.SteamLink,
		Wishes:    user.Wishes,
		Telegram:  user.TGId != nil && *user.TGId > 0,
		Role:      int(user.Role),
		RoleLabel: user.Role.String(),
	}
}

func UserModelToSelfDomain(user UserModel) UserSelfDomain {
	return UserSelfDomain{
		UserDomain: UserModelToDomain(user),
		Email:      user.Email,
		Login:      user.Login,
	}
}

func UserModelToStaffDomain(user UserModel) UserStaffDomain {
	return UserStaffDomain{
		UserDomain: UserModelToDomain(user),
	}
}

func UserModelToGrandDomain(user UserModel, grandPair EventMemberPairModel) UserGrandDomain {
	return UserGrandDomain{
		SteamLink:   user.SteamLink,
		Wishes:      user.Wishes,
		Region:      RegionModelToDomain(user.Region),
		Status:      int(grandPair.Status),
		StatusLabel: grandPair.Status.String(),
	}
}

func UserModelsToStaffDomains(users []UserModel) []UserStaffDomain {
	domains := make([]UserStaffDomain, 0)
	for _, user := range users {
		domains = append(domains, UserModelToStaffDomain(user))
	}
	return domains
}

// -- Регион

func RegionModelToDomain(region RegionModel) RegionDomain {
	return RegionDomain{
		Id:          region.ID,
		Name:        region.Name,
		Description: region.Description,
		Currency:    region.Currency,
	}
}

func RegionModelsToDomains(regions []RegionModel) []RegionDomain {
	domains := make([]RegionDomain, 0)
	for _, region := range regions {
		domains = append(domains, RegionModelToDomain(region))
	}
	return domains
}

// -- Событие

func EventModelToShortDomain(event EventModel) EventShortDomain {
	return EventShortDomain{
		Id:           event.ID,
		Name:         event.Name,
		Description:  event.Description,
		Capacity:     event.Capacity,
		Status:       int(event.Status),
		StatusLabel:  event.Status.String(),
		MembersCount: len(event.Members),
	}
}

func EventModelToPublicDomain(event EventModel) EventPublicDomain {
	return EventPublicDomain{
		EventShortDomain: EventModelToShortDomain(event),
		RegionPairs:      EventRegionPairsToPublicDomains(event.RegionPairs),
	}
}

func EventModelToDomain(event EventModel) EventDomain {
	return EventDomain{
		EventShortDomain: EventModelToShortDomain(event),
		Members:          EventMembersToDomains(event.Members),
		RegionPairs:      EventRegionPairsToDomains(event.RegionPairs),
	}
}

func EventModelsToShortDomains(events []EventModel) []EventShortDomain {
	domains := make([]EventShortDomain, 0)
	for _, event := range events {
		domains = append(domains, EventModelToShortDomain(event))
	}
	return domains
}

func EventModelsToPublicDomains(events []EventModel) []EventPublicDomain {
	domains := make([]EventPublicDomain, 0)
	for _, event := range events {
		domains = append(domains, EventModelToPublicDomain(event))
	}
	return domains
}

func EventModelsToDomains(events []EventModel) []EventDomain {
	domains := make([]EventDomain, 0)
	for _, event := range events {
		domains = append(domains, EventModelToDomain(event))
	}
	return domains
}

// -- Пары регионов события

func EventRegionPairToPublicDomain(pair EventRegionPairModel) EventRegionPairPublicDomain {
	return EventRegionPairPublicDomain{
		Id:             pair.ID,
		RegionGiver:    RegionModelToDomain(pair.RegionGiver),
		RegionReceiver: RegionModelToDomain(pair.RegionReceiver),
		Budget:         pair.Budget,
	}
}

func EventRegionPairToDomain(pair EventRegionPairModel) EventRegionPairDomain {
	return EventRegionPairDomain{
		EventRegionPairPublicDomain: EventRegionPairToPublicDomain(pair),
		MemberPair:                  EventMemberPairsToDomains(pair.MemberPairs),
	}
}

func EventRegionPairsToPublicDomains(pairs []EventRegionPairModel) []EventRegionPairPublicDomain {
	domains := make([]EventRegionPairPublicDomain, 0)
	for _, pair := range pairs {
		domains = append(domains, EventRegionPairToPublicDomain(pair))
	}
	return domains
}

func EventRegionPairsToDomains(pairs []EventRegionPairModel) []EventRegionPairDomain {
	domains := make([]EventRegionPairDomain, 0)
	for _, pair := range pairs {
		domains = append(domains, EventRegionPairToDomain(pair))
	}
	return domains
}

// -- Участник события

func EventMemberToShortDomain(member EventMemberModel) EventMemberShortDomain {
	return EventMemberShortDomain{
		Id:          member.ID,
		Description: member.Description,
		Status:      int(member.Status),
		StatusLabel: member.Status.String(),
	}
}

func EventMemberToDomain(member EventMemberModel) EventMemberDomain {
	return EventMemberDomain{
		EventMemberShortDomain: EventMemberToShortDomain(member),
		User:                   UserModelToDomain(member.User),
	}
}

func EventMemberToInPairDomain(member EventMemberModel) EventMemberInPairDomain {
	return EventMemberInPairDomain{
		Id:          member.ID,
		UserId:      member.User.ID,
		UserName:    member.User.Name,
		Region:      RegionModelToDomain(member.User.Region),
		Status:      int(member.Status),
		StatusLabel: member.Status.String(),
	}
}

func EventMemberToShortDomains(members []EventMemberModel) []EventMemberShortDomain {
	domains := make([]EventMemberShortDomain, 0)
	for _, member := range members {
		domains = append(domains, EventMemberToShortDomain(member))
	}
	return domains
}

func EventMembersToDomains(members []EventMemberModel) []EventMemberDomain {
	domains := make([]EventMemberDomain, 0)
	for _, member := range members {
		domains = append(domains, EventMemberToDomain(member))
	}
	return domains
}

func EventMembersToInPairDomains(members []EventMemberModel) []EventMemberInPairDomain {
	domains := make([]EventMemberInPairDomain, 0)
	for _, member := range members {
		domains = append(domains, EventMemberToInPairDomain(member))
	}
	return domains
}

// -- Пары участников события

func EventMemberPairToDomain(memberPair EventMemberPairModel) EventMemberPairDomain {
	return EventMemberPairDomain{
		Id:             memberPair.ID,
		MemberGiver:    EventMemberToInPairDomain(memberPair.MemberGiver),
		MemberReceiver: EventMemberToInPairDomain(memberPair.MemberReceiver),
		Status:         int(memberPair.Status),
		StatusLabel:    memberPair.Status.String(),
		Reports:        GiftReportsToDomains(memberPair.Reports),
	}
}

func EventMemberPairsToDomains(memberPairs []EventMemberPairModel) []EventMemberPairDomain {
	domains := make([]EventMemberPairDomain, 0)
	for _, memberPair := range memberPairs {
		domains = append(domains, EventMemberPairToDomain(memberPair))
	}
	return domains
}

func SantaToDomain(pair EventMemberPairModel) SantaPairDomain {
	return SantaPairDomain{
		Id:          pair.ID,
		StatusLabel: pair.Status.String(),
		Status:      int(pair.Status),
		Budget:      pair.RegionPair.Budget,
		Reports:     GiftReportsToDomains(pair.Reports),
	}
}

func GrandToDomain(pair EventMemberPairModel) GrandPairDomain {
	return GrandPairDomain{
		Id:          pair.ID,
		StatusLabel: pair.Status.String(),
		Status:      int(pair.Status),
		Reports:     GrandReportsToDomains(pair.Reports),
	}
}

func GiftReportToDomain(giftReport GiftReportModel) GiftReportDomain {
	return GiftReportDomain{
		Id:            giftReport.ID,
		GameName:      giftReport.GameName,
		GiftType:      int(giftReport.GiftType),
		GiftTypeLabel: giftReport.GiftType.String(),
		GiftImagePath: giftReport.GiftImagePath,
		Status:        int(giftReport.Status),
		StatusLabel:   giftReport.Status.String(),
	}
}

func GiftReportsToDomains(giftReports []GiftReportModel) []GiftReportDomain {
	domains := make([]GiftReportDomain, 0)
	for _, giftReport := range giftReports {
		domains = append(domains, GiftReportToDomain(giftReport))
	}
	return domains
}

func GrandReportToDomain(giftReport GiftReportModel) GrandReportDomain {
	return GrandReportDomain{
		Id:            giftReport.ID,
		GiftType:      int(giftReport.GiftType),
		GiftTypeLabel: giftReport.GiftType.String(),
		Status:        int(giftReport.Status),
		StatusLabel:   giftReport.Status.String(),
	}
}

func GrandReportsToDomains(giftReports []GiftReportModel) []GrandReportDomain {
	domains := make([]GrandReportDomain, 0)
	for _, giftReport := range giftReports {
		domains = append(domains, GrandReportToDomain(giftReport))
	}
	return domains
}
