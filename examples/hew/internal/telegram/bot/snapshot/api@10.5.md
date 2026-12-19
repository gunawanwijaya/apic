<!-- hew:origin /bots/api-changelog.md -->
# Bot API changelog


> The Bot API is an HTTP-based interface created for developers keen on building bots for Telegram.
To learn how to create and set up a bot, please consult our [**Introduction to Bots »**](/bots.md)

You will find all changes to our [**Bot API**](/bots/api.md) on this page.

### Recent changes

>Subscribe to [@BotNews](https://t.me/botnews) to be the first to know about the latest updates and join the discussion in [@BotTalk](https://t.me/bottalk)

### 2026

#### November 22, 2026

**Bot API 10.5**

**Bot Settings**

- Added the method [setMySettings](/bots/api/methods/setmysettings.md), allowing bots to change their settings, including inline mode settings, privacy mode, the ability to be added to groups, forum topic mode in private chats, and the mode of receiving callback queries.
- Added the ability to receive callback queries from buttons in messages sent by the bot with the field *inline_message_id* instead of the field *message* in the class [CallbackQuery](/bots/api/types/callbackquery.md), depending on the parameter *callback_query_mode* of the method [setMySettings](/bots/api/methods/setmysettings.md).
- Added the ability for bots to show the list of topics in a sidebar in private chats with the bot using the parameter *has_topic_sidebar* of the method [setMySettings](/bots/api/methods/setmysettings.md).
- Split out the class [BotFullInfo](/bots/api/types/botfullinfo.md) from the class [User](/bots/api/types/user.md) and changed the return type of the method [getMe](/bots/api/methods/getme.md) to *BotFullInfo*. The fields that were returned only in [getMe](/bots/api/methods/getme.md) were removed from the class [User](/bots/api/types/user.md).
- Added the field *active_usernames* to the class [BotFullInfo](/bots/api/types/botfullinfo.md), allowing the bot to get the list of all its active usernames.
- Added the field *inline_query_placeholder* to the class [BotFullInfo](/bots/api/types/botfullinfo.md), allowing the bot to get its placeholder for inline queries.
- Added the field *needs_inline_query_location* to the class [BotFullInfo](/bots/api/types/botfullinfo.md), allowing the bot to check whether it requests the location of the user with every inline query.
- Added the field *has_topic_sidebar* to the class [BotFullInfo](/bots/api/types/botfullinfo.md), allowing the bot to check whether topics in private chats with the bot are shown in a sidebar.

**General**

- Added the ability for bot owners to invite up to 10 users at once to private chats with the bot by pressing the link `https://t.me/botinvite/<bot_username>`. The bot can send messages to the invited users.
- Added the field *inviter* to the class [WriteAccessAllowed](/bots/api/types/writeaccessallowed.md) for service messages about users invited to the private chat with the bot by the owner of the bot.
- Replaced the field *text* with the field *blocks* in the classes [RichBlockExpandableBlockQuotation](/bots/api/types/richblockexpandableblockquotation.md) and [InputRichBlockExpandableBlockQuotation](/bots/api/types/inputrichblockexpandableblockquotation.md), allowing expandable block quotations to contain arbitrary blocks.

#### November 9, 2026

**Bot API 10.4**

**Widgets**

- Added the class [Widget](/bots/api/types/widget.md) and the field *widget* to the classes [Message](/bots/api/types/message.md) and [ExternalReplyInfo](/bots/api/types/externalreplyinfo.md) for messages with [HTML widgets](/bots/widgets.md).
- Added the method [sendWidget](/bots/api/methods/sendwidget.md), allowing bots to send messages with HTML widgets. Currently, in the production environment, widgets can be sent only to private chats, and sent widgets automatically have protected content and therefore can't be forwarded.
- Added the method [sendSharedWidget](/bots/api/methods/sendsharedwidget.md), allowing bots to send again shared widgets created by the bot.
- Added the class [WidgetQuery](/bots/api/types/widgetquery.md) and the field *widget_query* to the class [Update](/bots/api/types/update.md) for queries sent to the bot by widgets in messages sent by the bot or via the bot.
- Added the class [SharedWidgetQuery](/bots/api/types/sharedwidgetquery.md) and the field *shared_widget_query* to the class [Update](/bots/api/types/update.md) for queries sent to the bot from forwarded messages with shared widgets.
- Added the classes [WidgetQueryType](/bots/api/types/widgetquerytype.md), [WidgetQueryTypeData](/bots/api/types/widgetquerytypedata.md), [WidgetQueryTypeSignData](/bots/api/types/widgetquerytypesigndata.md), [WidgetQueryTypeSentTransaction](/bots/api/types/widgetquerytypesenttransaction.md) and [WidgetQueryWallet](/bots/api/types/widgetquerywallet.md), describing the type of a query from a widget. A query can contain data for the bot together with the TON wallet card of the user, data signed by a TON wallet of the user, or a notification about a transaction sent from a TON wallet of the user.
- Added the method [answerWidgetQuery](/bots/api/methods/answerwidgetquery.md), allowing bots to answer queries from widgets.
- Added the method [editMessageWidgetData](/bots/api/methods/editmessagewidgetdata.md), allowing bots to change data of a widget in a message.
- Added the method [editSharedWidgetData](/bots/api/methods/editsharedwidgetdata.md), allowing bots to change public data of a shared widget.
- Added the classes [InputWidgetMessageContent](/bots/api/types/inputwidgetmessagecontent.md) and [InputSharedWidgetMessageContent](/bots/api/types/inputsharedwidgetmessagecontent.md), allowing bots to send widgets in response to inline queries. Currently, widgets can't be sent in response to inline queries in the production environment.
- Widget messages can't be copied using the methods [copyMessage](/bots/api/methods/copymessage.md) and [copyMessages](/bots/api/methods/copymessages.md).
- The right *can_send_other_messages* in the classes [ChatPermissions](/bots/api/types/chatpermissions.md) and [ChatMemberRestricted](/bots/api/types/chatmemberrestricted.md) now also allows sending widgets.

**Ephemeral messages**

- Allowed bots to send ephemeral replies to callback queries in any chat except channel direct messages chats by specifying *callback_query_id* without *receiver_user_id* in the parameter *ephemeral_message_parameters* of the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendRichMessage](/bots/api/methods/sendrichmessage.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendContact](/bots/api/methods/sendcontact.md), [sendDocument](/bots/api/methods/senddocument.md), [sendLivePhoto](/bots/api/methods/sendlivephoto.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendVideoNote](/bots/api/methods/sendvideonote.md) and [sendVoice](/bots/api/methods/sendvoice.md).
- The field *receiver_user_id* of the class [EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md) and the parameter *chat_id* of the mentioned methods are optional now.

**Quotes from rich messages**

- Added the field *rich_texts* to the class [TextQuote](/bots/api/types/textquote.md) for quotes chosen from a [RichMessage](/bots/api/types/richmessage.md).
- Added the field *quote_rich_texts* to the class [ReplyParameters](/bots/api/types/replyparameters.md), allowing bots to quote rich messages.

**TON wallet**

- Added the classes [TonWalletCard](/bots/api/types/tonwalletcard.md), [TonWalletCardSticker](/bots/api/types/tonwalletcardsticker.md), [TonNft](/bots/api/types/tonnft.md) and [TonNftAttribute](/bots/api/types/tonnftattribute.md), and the field *ton_wallet_card* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the class [TonWalletTransfer](/bots/api/types/tonwallettransfer.md) and the field *ton_wallet_transfer* to the class [Message](/bots/api/types/message.md) for service messages about transfers with a TON wallet.
- Renamed the class StoryAreaPosition to [AreaPosition](/bots/api/types/areaposition.md), because it is now also used to describe the position of stickers on TON wallet cards.

**Chat share themes**

- Added the classes [ChatShareTheme](/bots/api/types/chatsharetheme.md), [ChatShareThemeEmoji](/bots/api/types/chatsharethemeemoji.md) and [ChatShareThemeUniqueGift](/bots/api/types/chatsharethemeuniquegift.md), and the field *share_theme* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md), describing the theme of the screen for sharing a link to a user or a chat.
- Added the classes [EmojiType](/bots/api/types/emojitype.md), [EmojiTypeEmoji](/bots/api/types/emojitypeemoji.md) and [EmojiTypeCustomEmoji](/bots/api/types/emojitypecustomemoji.md).
- Added the classes [ChatShareThemeBackdrop](/bots/api/types/chatsharethemebackdrop.md) and [ChatShareThemeBackdrops](/bots/api/types/chatsharethemebackdrops.md) and the method [getChatShareThemeBackdrops](/bots/api/methods/getchatsharethemebackdrops.md).

**Gifts**

- Added the method [getUniqueGift](/bots/api/methods/getuniquegift.md), allowing bots to get information about a unique gift by its name.
- Added the method [deleteBusinessAccountGift](/bots/api/methods/deletebusinessaccountgift.md), allowing bots to delete regular gifts owned by a managed business account without receiving Telegram Stars for them.

**General**

- Allowed users with a Telegram Premium subscription to assign secondary usernames ending with "agent", "ai", "app", "game", or "gay" to up to 2 owned bots. Such usernames can be suggested in the field *suggested_username* of the class [KeyboardButtonRequestManagedBot](/bots/api/types/keyboardbuttonrequestmanagedbot.md).
- Added the class [RichTextTonAddress](/bots/api/types/richtexttonaddress.md) representing an address in the TON blockchain in a [RichMessage](/bots/api/types/richmessage.md).
- Added the type "ton_address" to the class [MessageEntity](/bots/api/types/messageentity.md) for addresses in the TON blockchain.
- Added the type "bank_card_number" to the class [MessageEntity](/bots/api/types/messageentity.md) for bank card numbers.
- Added the parameters *custom_description_parse_mode* and *custom_description_entities* to the methods [verifyUser](/bots/api/methods/verifyuser.md) and [verifyChat](/bots/api/methods/verifychat.md).
- Added the class [PaidMessagesWaived](/bots/api/types/paidmessageswaived.md) and the field *paid_messages_waived* to the class [Message](/bots/api/types/message.md) for service messages about the sender using a link which allows sending messages without paying Telegram Stars.
- Added the ability to create links to topics in private chats with the bot in the format `https://t.me/<bot_username>/<message_thread_id>`. Such a link opens the topic only for the user in the private chat with whom the topic exists.

#### August 24, 2026

**Bot API 10.3**

**Rich Messages**

- Added the class [RichMessageButton](/bots/api/types/richmessagebutton.md) representing a button in a [RichMessage](/bots/api/types/richmessage.md).
- Added the class [RichTextButton](/bots/api/types/richtextbutton.md).
- Added the classes [RichBlockButtons](/bots/api/types/richblockbuttons.md) and [InputRichBlockButtons](/bots/api/types/inputrichblockbuttons.md).
- Added the field *is_compact* to the classes [RichBlockTable](/bots/api/types/richblocktable.md) and [InputRichBlockTable](/bots/api/types/inputrichblocktable.md).
- Added the classes [RichBlockExpandableBlockQuotation](/bots/api/types/richblockexpandableblockquotation.md) and [InputRichBlockExpandableBlockQuotation](/bots/api/types/inputrichblockexpandableblockquotation.md) representing a block quotation, which can be expanded or collapsed back.
- Added the classes [RichBlockDocument](/bots/api/types/richblockdocument.md) and [InputRichBlockDocument](/bots/api/types/inputrichblockdocument.md), containing a file.
- Added support for links of the form `tg://document?id=` for general file uploads in rich messages.

**Ephemeral messages**

- Added the class [EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md) and replaced the parameters *receiver_user_id* and *callback_query_id* in the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendLivePhoto](/bots/api/methods/sendlivephoto.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendContact](/bots/api/methods/sendcontact.md), [sendLocation](/bots/api/methods/sendlocation.md) and [sendVenue](/bots/api/methods/sendvenue.md) with the parameter *ephemeral_message_parameters*.
- Added the parameter *ephemeral_message_parameters* to the method [sendRichMessage](/bots/api/methods/sendrichmessage.md).
- Added the field *replace_callback_query_message* to the class [EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md), which allows bots to show an ephemeral message in place of the original message.
- Supported upload of new files in [editEphemeralMessageMedia](/bots/api/methods/editephemeralmessagemedia.md).
- Added the parameter *show_caption_above_media* to the method [editEphemeralMessageCaption](/bots/api/methods/editephemeralmessagecaption.md).
- Added the parameter *rich_message* to the method [editEphemeralMessageText](/bots/api/methods/editephemeralmessagetext.md).
- Added the field *can_send_welcome_messages* to the classes [ChatAdministratorRights](/bots/api/types/chatadministratorrights.md) and [ChatMemberAdministrator](/bots/api/types/chatmemberadministrator.md).
- Added the parameter *can_send_welcome_messages* to the method [promoteChatMember](/bots/api/methods/promotechatmember.md).

**Reply markup**

- Added the class [DisabledButton](/bots/api/types/disabledbutton.md) and the field *disabled* to the class [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md).
- Added the field *force_reply* to the classes [InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) and [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md).

**General**

- Added the parameters *can_stop* and *keep_on_stop* to the methods [sendMessageDraft](/bots/api/methods/sendmessagedraft.md) and [sendRichMessageDraft](/bots/api/methods/sendrichmessagedraft.md).
- Added updates about user stopping message generation, represented by the class [MessageGenerationStopped](/bots/api/types/messagegenerationstopped.md) and the field *stopped_message_generation* in the class [Update](/bots/api/types/update.md).
- Added the class [CommunityChatJoined](/bots/api/types/communitychatjoined.md) and the field *community_chat_joined* to the class [Message](/bots/api/types/message.md) for service messages about join of a chat from a community.
- Added the fields *text*, *entities* and *is_private* to the class [UniqueGiftInfo](/bots/api/types/uniquegiftinfo.md).

#### July 14, 2026

**Bot API 10.2**

**Rich Messages**

- Added the class [InputRichMessageMedia](/bots/api/types/inputrichmessagemedia.md) and the field *media* to the class [InputRichMessage](/bots/api/types/inputrichmessage.md), allowing bots to explicitly specify media used in *markdown* or *html* formatting when sending a rich message.
- Added the class [InputMediaVoiceNote](/bots/api/types/inputmediavoicenote.md), representing a voice message to be sent.
- Added the class [InputRichBlockListItem](/bots/api/types/inputrichblocklistitem.md), which represents an item in a list to be sent.
- Added the classes [InputRichBlockParagraph](/bots/api/types/inputrichblockparagraph.md), [InputRichBlockSectionHeading](/bots/api/types/inputrichblocksectionheading.md), [InputRichBlockPreformatted](/bots/api/types/inputrichblockpreformatted.md), [InputRichBlockFooter](/bots/api/types/inputrichblockfooter.md), [InputRichBlockDivider](/bots/api/types/inputrichblockdivider.md), [InputRichBlockMathematicalExpression](/bots/api/types/inputrichblockmathematicalexpression.md), [InputRichBlockAnchor](/bots/api/types/inputrichblockanchor.md), [InputRichBlockList](/bots/api/types/inputrichblocklist.md), [InputRichBlockBlockQuotation](/bots/api/types/inputrichblockblockquotation.md), [InputRichBlockPullQuotation](/bots/api/types/inputrichblockpullquotation.md), [InputRichBlockCollage](/bots/api/types/inputrichblockcollage.md), [InputRichBlockSlideshow](/bots/api/types/inputrichblockslideshow.md), [InputRichBlockTable](/bots/api/types/inputrichblocktable.md), [InputRichBlockDetails](/bots/api/types/inputrichblockdetails.md), [InputRichBlockMap](/bots/api/types/inputrichblockmap.md), [InputRichBlockAnimation](/bots/api/types/inputrichblockanimation.md), [InputRichBlockAudio](/bots/api/types/inputrichblockaudio.md), [InputRichBlockPhoto](/bots/api/types/inputrichblockphoto.md), [InputRichBlockVideo](/bots/api/types/inputrichblockvideo.md), [InputRichBlockVoiceNote](/bots/api/types/inputrichblockvoicenote.md) and [InputRichBlockThinking](/bots/api/types/inputrichblockthinking.md), which represent different types of blocks available to format an outgoing rich message.
- Added the field *blocks* to the class [InputRichMessage](/bots/api/types/inputrichmessage.md), allowing bots to specify rich message formatting via block entities.

**Ephemeral Messages**

- Introduced support for [Ephemeral Messages](/bots/features.md#ephemeral-messages), allowing bots to send group messages and receive commands that are visible only to a specific user and the bot.
- Added the field *is_ephemeral* to the class [BotCommand](/bots/api/types/botcommand.md).
- Added the field *receiver_user* to the class [Message](/bots/api/types/message.md).
- Added the field *ephemeral_message_id* to the class [Message](/bots/api/types/message.md).
- Added the parameters *receiver_user_id* and *callback_query_id* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendLivePhoto](/bots/api/methods/sendlivephoto.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendContact](/bots/api/methods/sendcontact.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md).
- Added the field *ephemeral_message_id* to the class [ReplyParameters](/bots/api/types/replyparameters.md), allowing bots to reply to ephemeral messages.
- Marked the field *message_id* in the class [ReplyParameters](/bots/api/types/replyparameters.md) as optional if the field *ephemeral_message_id* is present.
- Added the methods [editEphemeralMessageText](/bots/api/methods/editephemeralmessagetext.md), [editEphemeralMessageMedia](/bots/api/methods/editephemeralmessagemedia.md), [editEphemeralMessageCaption](/bots/api/methods/editephemeralmessagecaption.md), and  [editEphemeralMessageReplyMarkup](/bots/api/methods/editephemeralmessagereplymarkup.md) allowing bots to edit ephemeral messages.
- Added the method [deleteEphemeralMessage](/bots/api/methods/deleteephemeralmessage.md) allowing bots to delete ephemeral messages.

**Communities**

- Introduced initial support for **Communities** - several supergroups, channels, and bots linked together around a shared topic or audience.
- Added the class [Community](/bots/api/types/community.md) which represents a community.
- Added the class [CommunityChatAdded](/bots/api/types/communitychatadded.md) and the field *community_chat_added* to the class [Message](/bots/api/types/message.md).
- Added the class [CommunityChatRemoved](/bots/api/types/communitychatremoved.md) and the field *community_chat_removed* to the class [Message](/bots/api/types/message.md).
- Added the field *community* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).

**General**

- Added updates about changes to a user payment subscription, represented by the class [BotSubscriptionUpdated](/bots/api/types/botsubscriptionupdated.md) and the field *subscription* in the class [Update](/bots/api/types/update.md).
- Hardened the security of Mini Apps by disallowing the usage of Mini App methods from origins different from the original Mini App domain. The protection will be automatically enabled for all Mini Apps on July 20, 2026. You can opt-out from the protection through the [@BotFather](https://t.me/BotFather) Mini App. If you do so, you acknowledge that it is the responsibility of the bot to ensure that the Mini App has no links to untrusted sites.

#### June 11, 2026

**Bot API 10.1**

**Rich Messages**

- Added support for [Rich Messages](/bots/features.md#rich-messages), allowing bots to send highly structured text and stream AI-generated replies with seamless rich formatting.
- Added the classes [RichTextBold](/bots/api/types/richtextbold.md), [RichTextItalic](/bots/api/types/richtextitalic.md), [RichTextUnderline](/bots/api/types/richtextunderline.md), [RichTextStrikethrough](/bots/api/types/richtextstrikethrough.md), [RichTextSpoiler](/bots/api/types/richtextspoiler.md), [RichTextDateTime](/bots/api/types/richtextdatetime.md), [RichTextTextMention](/bots/api/types/richtexttextmention.md), [RichTextSubscript](/bots/api/types/richtextsubscript.md), [RichTextSuperscript](/bots/api/types/richtextsuperscript.md), [RichTextMarked](/bots/api/types/richtextmarked.md), [RichTextCode](/bots/api/types/richtextcode.md), [RichTextCustomEmoji](/bots/api/types/richtextcustomemoji.md), [RichTextMathematicalExpression](/bots/api/types/richtextmathematicalexpression.md), [RichTextUrl](/bots/api/types/richtexturl.md), [RichTextEmailAddress](/bots/api/types/richtextemailaddress.md), [RichTextPhoneNumber](/bots/api/types/richtextphonenumber.md), [RichTextBankCardNumber](/bots/api/types/richtextbankcardnumber.md), [RichTextMention](/bots/api/types/richtextmention.md), [RichTextHashtag](/bots/api/types/richtexthashtag.md), [RichTextCashtag](/bots/api/types/richtextcashtag.md), [RichTextBotCommand](/bots/api/types/richtextbotcommand.md), [RichTextAnchor](/bots/api/types/richtextanchor.md), [RichTextAnchorLink](/bots/api/types/richtextanchorlink.md), [RichTextReference](/bots/api/types/richtextreference.md) and [RichTextReferenceLink](/bots/api/types/richtextreferencelink.md), which represent different types of rich formatted text.
- Added the class [RichText](/bots/api/types/richtext.md), which represents rich formatted text.
- Added the class [RichBlockCaption](/bots/api/types/richblockcaption.md), which represents the caption of a rich formatted text.
- Added the class [RichBlockTableCell](/bots/api/types/richblocktablecell.md), which represents a cell in a table.
- Added the class [RichBlockListItem](/bots/api/types/richblocklistitem.md), which represents an item in a list.
- Added the classes [RichBlockParagraph](/bots/api/types/richblockparagraph.md), [RichBlockSectionHeading](/bots/api/types/richblocksectionheading.md), [RichBlockPreformatted](/bots/api/types/richblockpreformatted.md), [RichBlockFooter](/bots/api/types/richblockfooter.md), [RichBlockDivider](/bots/api/types/richblockdivider.md), [RichBlockMathematicalExpression](/bots/api/types/richblockmathematicalexpression.md), [RichBlockAnchor](/bots/api/types/richblockanchor.md), [RichBlockList](/bots/api/types/richblocklist.md), [RichBlockBlockQuotation](/bots/api/types/richblockblockquotation.md), [RichBlockPullQuotation](/bots/api/types/richblockpullquotation.md), [RichBlockCollage](/bots/api/types/richblockcollage.md), [RichBlockSlideshow](/bots/api/types/richblockslideshow.md), [RichBlockTable](/bots/api/types/richblocktable.md), [RichBlockDetails](/bots/api/types/richblockdetails.md), [RichBlockMap](/bots/api/types/richblockmap.md), [RichBlockAnimation](/bots/api/types/richblockanimation.md), [RichBlockAudio](/bots/api/types/richblockaudio.md), [RichBlockPhoto](/bots/api/types/richblockphoto.md), [RichBlockVideo](/bots/api/types/richblockvideo.md), [RichBlockVoiceNote](/bots/api/types/richblockvoicenote.md) and [RichBlockThinking](/bots/api/types/richblockthinking.md), which represent different types of blocks in a rich formatted message.
- Added the class [RichBlock](/bots/api/types/richblock.md), which represents a block in a rich formatted message.
- Added the class [RichMessage](/bots/api/types/richmessage.md), which represents a rich formatted message.
- Added the field *rich_message* to the class [Message](/bots/api/types/message.md).
- Added the class [InputRichMessage](/bots/api/types/inputrichmessage.md), describing a rich message to send.
- Added the class [InputRichMessageContent](/bots/api/types/inputrichmessagecontent.md) and allowed it to be used as [InputMessageContent](/bots/api/types/inputmessagecontent.md) in results of inline, guest, and Web App queries.
- Added the method [sendRichMessage](/bots/api/methods/sendrichmessage.md), allowing bots to send rich messages.
- Added the method [sendRichMessageDraft](/bots/api/methods/sendrichmessagedraft.md), allowing bots to stream partial rich messages.
- Added the parameter *rich_message* to the method [editMessageText](/bots/api/methods/editmessagetext.md), allowing bots to edit rich messages.

**Join Request Queries**

- Added the field *supports_join_request_queries* to the class [User](/bots/api/types/user.md).
- Added the field *guard_bot* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the field *query_id* to the class [ChatJoinRequest](/bots/api/types/chatjoinrequest.md).
- Added the method [answerChatJoinRequestQuery](/bots/api/methods/answerchatjoinrequestquery.md).
- Added the method [sendChatJoinRequestWebApp](/bots/api/methods/sendchatjoinrequestwebapp.md).

**Polls**

- Added the class [Link](/bots/api/types/link.md) and the field *link* to the class [PollMedia](/bots/api/types/pollmedia.md).
- Added the class [InputMediaLink](/bots/api/types/inputmedialink.md) and allowed it to be used as [InputPollOptionMedia](/bots/api/types/inputpolloptionmedia.md).

#### May 8, 2026

**Bot API 10.0**

**Guest Mode**

- Introduced support for [guest mode](/bots/features.md#guest-bots), allowing bots to receive certain messages and issue replies within chats they are not a member of.
- Added the field *supports_guest_queries* to the class [User](/bots/api/types/user.md).
- Added the fields *guest_bot_caller_user* and *guest_bot_caller_chat* to the class [Message](/bots/api/types/message.md).
- Added the field *guest_query_id* to the class [Message](/bots/api/types/message.md).
- Added the field *guest_message* to the class [Update](/bots/api/types/update.md).
- Added the class [SentGuestMessage](/bots/api/types/sentguestmessage.md) and the method [answerGuestQuery](/bots/api/methods/answerguestquery.md).

**Chat Management**

- Added the field *can_react_to_messages* to the classes [ChatMemberRestricted](/bots/api/types/chatmemberrestricted.md) and [ChatPermissions](/bots/api/types/chatpermissions.md).
- Added the parameter *return_bots* to the method [getChatAdministrators](/bots/api/methods/getchatadministrators.md).
- Added the method [deleteAllMessageReactions](/bots/api/methods/deleteallmessagereactions.md).
- Added the method [deleteMessageReaction](/bots/api/methods/deletemessagereaction.md).
- Added the ability to see certain messages sent by other bots in groups.

**Polls**

- Added the classes [InputMediaSticker](/bots/api/types/inputmediasticker.md), [InputMediaLocation](/bots/api/types/inputmedialocation.md), and [InputMediaVenue](/bots/api/types/inputmediavenue.md).
- Added the class [PollMedia](/bots/api/types/pollmedia.md), representing a media in a poll.
- Added the field *media* to the class [Poll](/bots/api/types/poll.md), allowing bots to see media in polls.
- Added the field *explanation_media* to the class [Poll](/bots/api/types/poll.md), allowing bots to see media in quiz explanations.
- Added the field *media* to the class [PollOption](/bots/api/types/polloption.md), allowing bots to see media in poll options.
- Added the class [InputPollMedia](/bots/api/types/inputpollmedia.md) and the parameters *media* and *explanation_media* to the method [sendPoll](/bots/api/methods/sendpoll.md), allowing bots to add media to polls.
- Added the class [InputPollOptionMedia](/bots/api/types/inputpolloptionmedia.md) and the field *media* to the class [InputPollOption](/bots/api/types/inputpolloption.md), allowing bots to add media to poll options.
- Added the field *members_only* to the class [Poll](/bots/api/types/poll.md).
- Added the parameter *members_only* to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the field *country_codes* to the class [Poll](/bots/api/types/poll.md).
- Added the parameter *country_codes* to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Decreased the minimum number of poll options from 2 to 1.

**Live photos**

- Added the class [LivePhoto](/bots/api/types/livephoto.md), which represents a photo with a short video.
- Added the class [InputMediaLivePhoto](/bots/api/types/inputmedialivephoto.md).
- Added the field *live_photo* to the classes [Message](/bots/api/types/message.md) and [ExternalReplyInfo](/bots/api/types/externalreplyinfo.md).
- Added the method [sendLivePhoto](/bots/api/methods/sendlivephoto.md), allowing bots to send live photos.
- Added the class [PaidMediaLivePhoto](/bots/api/types/paidmedialivephoto.md), which describes a paid media with a live photo.
- Added the class [InputPaidMediaLivePhoto](/bots/api/types/inputpaidmedialivephoto.md), allowing bots to send live photos as paid media.
- Allowed to use live photos in [sendMediaGroup](/bots/api/methods/sendmediagroup.md) and [editMessageMedia](/bots/api/methods/editmessagemedia.md),

**General**

- Allowed Business Bots to manage user accounts without a Telegram Premium subscription.
- Added the ability to send messages to other bots via username if both bots enabled bot-to-bot communication.
- Added the ability to reply to other bots from a business bot if the business bot enabled bot-to-bot communication.
- Allowed bots to pass an empty text in the method [sendMessageDraft](/bots/api/methods/sendmessagedraft.md).
- Added the class [BotAccessSettings](/bots/api/types/botaccesssettings.md) and the method [getManagedBotAccessSettings](/bots/api/methods/getmanagedbotaccesssettings.md).
- Added the method [setManagedBotAccessSettings](/bots/api/methods/setmanagedbotaccesssettings.md).
- Added the method [getUserPersonalChatMessages](/bots/api/methods/getuserpersonalchatmessages.md).

#### April 3, 2026

**Bot API 9.6**

**Managed Bots**

- Added the field *can_manage_bots* to the class [User](/bots/api/types/user.md).
- Added the class [KeyboardButtonRequestManagedBot](/bots/api/types/keyboardbuttonrequestmanagedbot.md) and the field *request_managed_bot* to the class [KeyboardButton](/bots/api/types/keyboardbutton.md).
- Added the class [ManagedBotCreated](/bots/api/types/managedbotcreated.md) and the field *managed_bot_created* to the class [Message](/bots/api/types/message.md).
- Added updates about the creation of managed bots and the change of their token, represented by the class [ManagedBotUpdated](/bots/api/types/managedbotupdated.md) and the field *managed_bot* in the class [Update](/bots/api/types/update.md).
- Added the methods [getManagedBotToken](/bots/api/methods/getmanagedbottoken.md) and [replaceManagedBotToken](/bots/api/methods/replacemanagedbottoken.md).
- Added the class [PreparedKeyboardButton](/bots/api/types/preparedkeyboardbutton.md) and the method [savePreparedKeyboardButton](/bots/api/methods/savepreparedkeyboardbutton.md), allowing bots to request users, chats and managed bots from Mini Apps.
- Added the method *requestChat* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added support for `https://t.me/newbot/{manager_bot_username}/{suggested_bot_username}[?name={suggested_bot_name}]` links, allowing bots to request the creation of a managed bot via a link.

**Polls**

- Added support for quizzes with multiple correct answers.
- Replaced the field *correct_option_id* with the field *correct_option_ids* in the class [Poll](/bots/api/types/poll.md).
- Replaced the parameter *correct_option_id* with the parameter *correct_option_ids* in the method [sendPoll](/bots/api/methods/sendpoll.md).
- Allowed to pass *allows_multiple_answers* for quizzes in the method [sendPoll](/bots/api/methods/sendpoll.md).
- Increased the maximum time for automatic poll closure to 2628000 seconds.
- Added the field *allows_revoting* to the class [Poll](/bots/api/types/poll.md).
- Added the parameter *allows_revoting* to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the parameter *shuffle_options* to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the parameter *allow_adding_options* to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the parameter *hide_results_until_closes* to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the fields *description* and *description_entities* to the class [Poll](/bots/api/types/poll.md).
- Added the parameters *description*, *description_parse_mode*, and *description_entities* to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the field *persistent_id* to the class [PollOption](/bots/api/types/polloption.md), representing a persistent identifier for the option.
- Added the field *option_persistent_ids* to the class [PollAnswer](/bots/api/types/pollanswer.md).
- Added the fields *added_by_user* and *added_by_chat* to the class [PollOption](/bots/api/types/polloption.md), denoting the user and the chat which added the option.
- Added the field *addition_date* to the class [PollOption](/bots/api/types/polloption.md), describing the date when the option was added.
- Added the class [PollOptionAdded](/bots/api/types/polloptionadded.md) and the field *poll_option_added* to the class [Message](/bots/api/types/message.md).
- Added the class [PollOptionDeleted](/bots/api/types/polloptiondeleted.md) and the field *poll_option_deleted* to the class [Message](/bots/api/types/message.md).
- Added the field *poll_option_id* to the class [ReplyParameters](/bots/api/types/replyparameters.md), allowing bots to reply to a specific poll option.
- Added the field *reply_to_poll_option_id* to the class [Message](/bots/api/types/message.md).
- Allowed "date_time" entities in [checklist](/bots/api/types/inputchecklist.md) title, [checklist task](/bots/api/types/inputchecklisttask.md) text, [TextQuote](/bots/api/types/textquote.md), [ReplyParameters](/bots/api/types/replyparameters.md) quote, [sendGift](/bots/api/methods/sendgift.md), and [giftPremiumSubscription](/bots/api/methods/giftpremiumsubscription.md).

#### March 1, 2026

**Bot API 9.5**

- Added the [MessageEntity](/bots/api/types/messageentity.md) type "date_time", allowing bots to show a formatted date and time to the user.
- Allowed all bots to use the method [sendMessageDraft](/bots/api/methods/sendmessagedraft.md).
- Added the field *tag* to the classes [ChatMemberMember](/bots/api/types/chatmembermember.md) and [ChatMemberRestricted](/bots/api/types/chatmemberrestricted.md).
- Added the method [setChatMemberTag](/bots/api/methods/setchatmembertag.md).
- Added the field *can_edit_tag* to the classes [ChatMemberRestricted](/bots/api/types/chatmemberrestricted.md) and [ChatPermissions](/bots/api/types/chatpermissions.md).
- Added the field *can_manage_tags* to the classes [ChatMemberAdministrator](/bots/api/types/chatmemberadministrator.md) and [ChatAdministratorRights](/bots/api/types/chatadministratorrights.md).
- Added the parameter *can_manage_tags* to the method [promoteChatMember](/bots/api/methods/promotechatmember.md).
- Added the field *sender_tag* to the class [Message](/bots/api/types/message.md).
- Added the field *iconCustomEmojiId* to the class [BottomButton](/bots/webapps.md#bottombutton).

#### February 9, 2026

**Bot API 9.4**

- Allowed bots to use custom emoji in messages directly sent by the bot to private, group and supergroup chats if the owner of the bot has a Telegram Premium subscription.
- Allowed bots to create topics in private chats using the method [createForumTopic](/bots/api/methods/createforumtopic.md).
- Allowed bots to prevent users from creating and deleting topics in private chats through a new setting in the [@BotFather](https://t.me/BotFather) Mini App.
- Added the field *allows_users_to_create_topics* to the class [User](/bots/api/types/user.md).
- Added the field *icon_custom_emoji_id* to the classes [KeyboardButton](/bots/api/types/keyboardbutton.md) and [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md), allowing bots to show a custom emoji on buttons if they are able to use custom emoji in the message.
- Added the field *style* to the classes [KeyboardButton](/bots/api/types/keyboardbutton.md) and [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md), allowing bots to change the color of buttons.
- Added the class [ChatOwnerLeft](/bots/api/types/chatownerleft.md) and the field *chat_owner_left* to the class [Message](/bots/api/types/message.md).
- Added the class [ChatOwnerChanged](/bots/api/types/chatownerchanged.md) and the field *chat_owner_changed* to the class [Message](/bots/api/types/message.md).
- Added the methods [setMyProfilePhoto](/bots/api/methods/setmyprofilephoto.md) and [removeMyProfilePhoto](/bots/api/methods/removemyprofilephoto.md), allowing bots to manage their profile picture.
- Added the class [VideoQuality](/bots/api/types/videoquality.md) and the field *qualities* to the class [Video](/bots/api/types/video.md) allowing bots to get information about other available qualities of a video.
- Added the field *first_profile_audio* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the class [UserProfileAudios](/bots/api/types/userprofileaudios.md) and the method [getUserProfileAudios](/bots/api/methods/getuserprofileaudios.md), allowing bots to fetch a list of audios added to the profile of a user.
- Added the field *rarity* to the class [UniqueGiftModel](/bots/api/types/uniquegiftmodel.md).
- Added the field *is_burned* to the class [UniqueGift](/bots/api/types/uniquegift.md).

### 2025

#### December 31, 2025

**Bot API 9.3**

**Topics in private chats**

- Added the field *has_topics_enabled* to the class [User](/bots/api/types/user.md), which can be used to determine whether forum topic mode is enabled for the bot in private chats.
- Added the method [sendMessageDraft](/bots/api/methods/sendmessagedraft.md), allowing partial messages to be streamed to a user while being generated.
- Supported the fields *message_thread_id* and *is_topic_message* in the class [Message](/bots/api/types/message.md) for messages in private chats with forum topic mode enabled.
- Supported the parameter *message_thread_id* in private chats with topics in the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendPaidMedia](/bots/api/methods/sendpaidmedia.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendPoll](/bots/api/methods/sendpoll.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [sendGame](/bots/api/methods/sendgame.md), [sendMediaGroup](/bots/api/methods/sendmediagroup.md), [copyMessage](/bots/api/methods/copymessage.md), [copyMessages](/bots/api/methods/copymessages.md), [forwardMessage](/bots/api/methods/forwardmessage.md), and [forwardMessages](/bots/api/methods/forwardmessages.md), allowing bots to send a message to a specific topic.
- Supported the parameter *message_thread_id* in private chats in the method [sendChatAction](/bots/api/methods/sendchataction.md), allowing bots to send chat actions to a specific topic in private chats.
- Supported the parameter *message_thread_id* in private chats with topics in the method [editForumTopic](/bots/api/methods/editforumtopic.md), [deleteForumTopic](/bots/api/methods/deleteforumtopic.md), and [unpinAllForumTopicMessages](/bots/api/methods/unpinallforumtopicmessages.md), allowing bots to manage topics in private chats.
- Added the field *is_name_implicit* to the classes [ForumTopic](/bots/api/types/forumtopic.md) and [ForumTopicCreated](/bots/api/types/forumtopiccreated.md).

**Gifts**

- Added the methods [getUserGifts](/bots/api/methods/getusergifts.md) and [getChatGifts](/bots/api/methods/getchatgifts.md).
- Replaced the field *last_resale_star_count* with the fields *last_resale_currency* and *last_resale_amount* in the class [UniqueGiftInfo](/bots/api/types/uniquegiftinfo.md).
- Replaced the parameter *exclude_limited* with the parameters *exclude_limited_upgradable* and *exclude_limited_non_upgradable* in the method [getBusinessAccountGifts](/bots/api/methods/getbusinessaccountgifts.md).
- Added the value "gifted_upgrade" as a possible value of *UniqueGiftInfo.origin* for messages about the upgrade of a gift that was purchased after it was sent.
- Added the value "offer" as a possible value of *UniqueGiftInfo.origin* for messages about the purchase of a gift through a purchase offer.
- Added the field *gift_upgrade_sent* to the class [Message](/bots/api/types/message.md).
- Added the field *gift_id* to the class [UniqueGift](/bots/api/types/uniquegift.md).
- Added the field *is_from_blockchain* to the class [UniqueGift](/bots/api/types/uniquegift.md).
- Added the parameter *exclude_from_blockchain* in the method [getBusinessAccountGifts](/bots/api/methods/getbusinessaccountgifts.md), to filter out gifts that were assigned from the TON blockchain.
- Added the fields *personal_total_count* and *personal_remaining_count* to the class [Gift](/bots/api/types/gift.md).
- Added the field *is_premium* to the classes [Gift](/bots/api/types/gift.md) and [UniqueGift](/bots/api/types/uniquegift.md).
- Added the field *is_upgrade_separate* to the classes [GiftInfo](/bots/api/types/giftinfo.md) and [OwnedGiftRegular](/bots/api/types/ownedgiftregular.md).
- Added the class [UniqueGiftColors](/bots/api/types/uniquegiftcolors.md) that describes the color scheme for a user's name, replies to messages and link previews based on a unique gift.
- Added the field *has_colors* to the class [Gift](/bots/api/types/gift.md).
- Added the field *colors* to the class [UniqueGift](/bots/api/types/uniquegift.md).
- Added the class [GiftBackground](/bots/api/types/giftbackground.md) and the field *background* to the class [Gift](/bots/api/types/gift.md).
- Added the field *unique_gift_variant_count* to the class [Gift](/bots/api/types/gift.md).
- Added the field *unique_gift_number* to the classes [GiftInfo](/bots/api/types/giftinfo.md) and [OwnedGiftRegular](/bots/api/types/ownedgiftregular.md).
- Added the field *gifts_from_channels* to the class [AcceptedGiftTypes](/bots/api/types/acceptedgifttypes.md).

**Miscellaneous**

- Allowed bots to disable their main username if they have additional active usernames purchased on Fragment.
- Allowed bots to disable the right *can_restrict_members* in channel chats.
- Added the method [repostStory](/bots/api/methods/repoststory.md), allowing bots to repost stories across different business accounts they manage.
- Added the class [UserRating](/bots/api/types/userrating.md) and the field *rating* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Increased the maximum price for paid media to 25000 Telegram Stars.
- Added the field *paid_message_star_count* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the parameter *message_effect_id* to the methods [forwardMessage](/bots/api/methods/forwardmessage.md) and [copyMessage](/bots/api/methods/copymessage.md).
- Added the field *unique_gift_colors* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the field *completed_by_chat* to the class [ChecklistTask](/bots/api/types/checklisttask.md).

#### August 15, 2025

**Bot API 9.2**

**Checklists**

- Added the field *checklist_task_id* to the class [ReplyParameters](/bots/api/types/replyparameters.md), allowing bots to reply to a specific checklist task.
- Added the field *reply_to_checklist_task_id* to the class [Message](/bots/api/types/message.md).

**Gifts**

- Added the field *publisher_chat* to the classes [Gift](/bots/api/types/gift.md) and [UniqueGift](/bots/api/types/uniquegift.md) which can be used to get information about the chat that published a gift.

**Direct Messages in Channels**

- Added the field *is_direct_messages* to the classes [Chat](/bots/api/types/chat.md) and [ChatFullInfo](/bots/api/types/chatfullinfo.md) which can be used to identify supergroups that are used as channel direct messages chats.
- Added the field *parent_chat* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md) which indicates the parent channel chat for a channel direct messages chat.
- Added the class [DirectMessagesTopic](/bots/api/types/directmessagestopic.md) and the field *direct_messages_topic* to the class [Message](/bots/api/types/message.md), describing a topic of a direct messages chat.
- Added the parameter *direct_messages_topic_id* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendPaidMedia](/bots/api/methods/sendpaidmedia.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [sendMediaGroup](/bots/api/methods/sendmediagroup.md), [copyMessage](/bots/api/methods/copymessage.md), [copyMessages](/bots/api/methods/copymessages.md), [forwardMessage](/bots/api/methods/forwardmessage.md) and [forwardMessages](/bots/api/methods/forwardmessages.md). This parameter can be used to send a message to a direct messages chat topic.

**Suggested Posts**

- Added the class [SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md) and the parameter *suggested_post_parameters* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendPaidMedia](/bots/api/methods/sendpaidmedia.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [copyMessage](/bots/api/methods/copymessage.md), [forwardMessage](/bots/api/methods/forwardmessage.md). This parameter can be used to send a suggested post to a direct messages chat topic.
- Added the method [approveSuggestedPost](/bots/api/methods/approvesuggestedpost.md), allowing bots to approve incoming suggested posts.
- Added the method [declineSuggestedPost](/bots/api/methods/declinesuggestedpost.md), allowing bots to decline incoming suggested posts.
- Added the field *can_manage_direct_messages* to the classes [ChatMemberAdministrator](/bots/api/types/chatmemberadministrator.md) and [ChatAdministratorRights](/bots/api/types/chatadministratorrights.md).
- Added the parameter *can_manage_direct_messages* to the method [promoteChatMember](/bots/api/methods/promotechatmember.md).
- Added the field *is_paid_post* to the class [Message](/bots/api/types/message.md), which can be used to identify paid posts. Such posts must not be deleted for 24 hours to receive the payment.
- Added the class [SuggestedPostPrice](/bots/api/types/suggestedpostprice.md), describing the price of a suggested post.
- Added the class [SuggestedPostInfo](/bots/api/types/suggestedpostinfo.md) and the field *suggested_post_info* to the class [Message](/bots/api/types/message.md), describing a suggested post.
- Added the class [SuggestedPostApproved](/bots/api/types/suggestedpostapproved.md) and the field *suggested_post_approved* to the class [Message](/bots/api/types/message.md), describing a service message about the approval of a suggested post.
- Added the class [SuggestedPostApprovalFailed](/bots/api/types/suggestedpostapprovalfailed.md) and the field *suggested_post_approval_failed* to the class [Message](/bots/api/types/message.md), describing a service message about the failed approval of a suggested post.
- Added the class [SuggestedPostDeclined](/bots/api/types/suggestedpostdeclined.md) and the field *suggested_post_declined* to the class [Message](/bots/api/types/message.md), describing a service message about the rejection of a suggested post.
- Added the class [SuggestedPostPaid](/bots/api/types/suggestedpostpaid.md) and the field *suggested_post_paid* to the class [Message](/bots/api/types/message.md), describing a service message about a successful payment for a suggested post.
- Added the class [SuggestedPostRefunded](/bots/api/types/suggestedpostrefunded.md) and the field *suggested_post_refunded* to the class [Message](/bots/api/types/message.md), describing a service message about a payment refund for a suggested post.

#### July 3, 2025

**Bot API 9.1**

**Checklists**

- Added the class [ChecklistTask](/bots/api/types/checklisttask.md) representing a task in a checklist.
- Added the class [Checklist](/bots/api/types/checklist.md) representing a checklist.
- Added the class [InputChecklistTask](/bots/api/types/inputchecklisttask.md) representing a task to add to a checklist.
- Added the class [InputChecklist](/bots/api/types/inputchecklist.md) representing a checklist to create.
- Added the field *checklist* to the classes [Message](/bots/api/types/message.md) and [ExternalReplyInfo](/bots/api/types/externalreplyinfo.md), describing a checklist in a message.
- Added the class [ChecklistTasksDone](/bots/api/types/checklisttasksdone.md) and the field *checklist_tasks_done* to the class [Message](/bots/api/types/message.md), describing a service message about status changes for tasks in a checklist (i.e., marked as done/not done).
- Added the class [ChecklistTasksAdded](/bots/api/types/checklisttasksadded.md) and the field *checklist_tasks_added* to the class [Message](/bots/api/types/message.md), describing a service message about the addition of new tasks to a checklist.
- Added the method [sendChecklist](/bots/api/methods/sendchecklist.md), allowing bots to send a checklist on behalf of a business account.
- Added the method [editMessageChecklist](/bots/api/methods/editmessagechecklist.md), allowing bots to edit a checklist on behalf of a business account.

**Gifts**

- Added the field *next_transfer_date* to the classes [OwnedGiftUnique](/bots/api/types/ownedgiftunique.md) and [UniqueGiftInfo](/bots/api/types/uniquegiftinfo.md).
- Added the field *last_resale_star_count* to the class [UniqueGiftInfo](/bots/api/types/uniquegiftinfo.md).
- Added "resale" as the possible value of the field *origin* in the class [UniqueGiftInfo](/bots/api/types/uniquegiftinfo.md).

**General**

- Increased the maximum number of options in a poll to 12.
- Added the method [getMyStarBalance](/bots/api/methods/getmystarbalance.md), allowing bots to get their current balance of Telegram Stars.
- Added the class [DirectMessagePriceChanged](/bots/api/types/directmessagepricechanged.md) and the field *direct_message_price_changed* to the class [Message](/bots/api/types/message.md), describing a service message about a price change for direct messages sent to the channel chat.
- Added the method *hideKeyboard* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).

#### April 11, 2025

**Bot API 9.0**

**Business Accounts**

- Added the class [BusinessBotRights](/bots/api/types/businessbotrights.md) and replaced the field *can_reply* with the field *rights* of the type [BusinessBotRights](/bots/api/types/businessbotrights.md) in the class [BusinessConnection](/bots/api/types/businessconnection.md).
- Added the method [readBusinessMessage](/bots/api/methods/readbusinessmessage.md), allowing bots to mark incoming messages as read on behalf of a business account.
- Added the method [deleteBusinessMessages](/bots/api/methods/deletebusinessmessages.md), allowing bots to delete messages on behalf of a business account.
- Added the method [setBusinessAccountName](/bots/api/methods/setbusinessaccountname.md), allowing bots to change the first and last name of a managed business account.
- Added the method [setBusinessAccountUsername](/bots/api/methods/setbusinessaccountusername.md), allowing bots to change the username of a managed business account.
- Added the method [setBusinessAccountBio](/bots/api/methods/setbusinessaccountbio.md), allowing bots to change the bio of a managed business account.
- Added the class [InputProfilePhoto](/bots/api/types/inputprofilephoto.md), describing a profile photo to be set.
- Added the methods [setBusinessAccountProfilePhoto](/bots/api/methods/setbusinessaccountprofilephoto.md) and [removeBusinessAccountProfilePhoto](/bots/api/methods/removebusinessaccountprofilephoto.md), allowing bots to change the profile photo of a managed business account.
- Added the method [setBusinessAccountGiftSettings](/bots/api/methods/setbusinessaccountgiftsettings.md), allowing bots to change the privacy settings pertaining to incoming gifts in a managed business account.
- Added the class [StarAmount](/bots/api/types/staramount.md) and the method [getBusinessAccountStarBalance](/bots/api/methods/getbusinessaccountstarbalance.md), allowing bots to check the current Telegram Star balance of a managed business account.
- Added the method [transferBusinessAccountStars](/bots/api/methods/transferbusinessaccountstars.md), allowing bots to transfer Telegram Stars from the balance of a managed business account to their own balance for withdrawal.
- Added the classes [OwnedGiftRegular](/bots/api/types/ownedgiftregular.md), [OwnedGiftUnique](/bots/api/types/ownedgiftunique.md), [OwnedGifts](/bots/api/types/ownedgifts.md) and the method [getBusinessAccountGifts](/bots/api/methods/getbusinessaccountgifts.md), allowing bots to fetch the list of gifts owned by a managed business account.
- Added the method [convertGiftToStars](/bots/api/methods/convertgifttostars.md), allowing bots to convert gifts received by a managed business account to Telegram Stars.
- Added the method [upgradeGift](/bots/api/methods/upgradegift.md), allowing bots to upgrade regular gifts received by a managed business account to unique gifts.
- Added the method [transferGift](/bots/api/methods/transfergift.md), allowing bots to transfer unique gifts owned by a managed business account.
- Added the classes [InputStoryContentPhoto](/bots/api/types/inputstorycontentphoto.md) and [InputStoryContentVideo](/bots/api/types/inputstorycontentvideo.md) representing the content of a story to post.
- Added the classes [StoryArea](/bots/api/types/storyarea.md), [StoryAreaPosition](/bots/api.md#storyareaposition), [LocationAddress](/bots/api/types/locationaddress.md), [StoryAreaTypeLocation](/bots/api/types/storyareatypelocation.md), [StoryAreaTypeSuggestedReaction](/bots/api/types/storyareatypesuggestedreaction.md), [StoryAreaTypeLink](/bots/api/types/storyareatypelink.md), [StoryAreaTypeWeather](/bots/api/types/storyareatypeweather.md) and [StoryAreaTypeUniqueGift](/bots/api/types/storyareatypeuniquegift.md), describing clickable active areas on stories.
- Added the method [postStory](/bots/api/methods/poststory.md), allowing bots to post a story on behalf of a managed business account.
- Added the method [editStory](/bots/api/methods/editstory.md), allowing bots to edit stories they had previously posted on behalf of a managed business account.
- Added the method [deleteStory](/bots/api/methods/deletestory.md), allowing bots to delete stories they had previously posted on behalf of a managed business account.

**Mini Apps**

- Added the field [DeviceStorage](/bots/webapps.md#devicestorage), allowing Mini Apps to use persistent local storage on the user's device.
- Added the field [SecureStorage](/bots/webapps.md#securestorage), allowing Mini Apps to use a secure local storage on the user's device for sensitive data.

**Gifts**

- Added the classes [UniqueGiftModel](/bots/api/types/uniquegiftmodel.md), [UniqueGiftSymbol](/bots/api/types/uniquegiftsymbol.md), [UniqueGiftBackdropColors](/bots/api/types/uniquegiftbackdropcolors.md), and [UniqueGiftBackdrop](/bots/api/types/uniquegiftbackdrop.md) to describe the properties of a unique gift.
- Added the class [UniqueGift](/bots/api/types/uniquegift.md) describing a gift that was upgraded to a unique one.
- Added the class [AcceptedGiftTypes](/bots/api/types/acceptedgifttypes.md) describing the types of gifts that are accepted by a user or a chat.
- Replaced the field *can_send_gift* with the field *accepted_gift_types* of the type [AcceptedGiftTypes](/bots/api/types/acceptedgifttypes.md) in the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the class [GiftInfo](/bots/api/types/giftinfo.md) and the field *gift* to the class [Message](/bots/api/types/message.md), describing a service message about a regular gift that was sent or received.
- Added the class [UniqueGiftInfo](/bots/api/types/uniquegiftinfo.md) and the field *unique_gift* to the class [Message](/bots/api/types/message.md), describing a service message about a unique gift that was sent or received.

**Telegram Premium**

- Added the method [giftPremiumSubscription](/bots/api/methods/giftpremiumsubscription.md), allowing bots to gift a user a Telegram Premium subscription paid in Telegram Stars.
- Added the field *premium_subscription_duration* to the class [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md) for transactions involving a Telegram Premium subscription purchased by the bot.
- Added the field *transaction_type* to the class [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md), simplifying the differentiation and processing of all transaction types.

**General**

- Increased the maximum price for paid media to 10000 Telegram Stars.
- Increased the maximum price for a subscription period to 10000 Telegram Stars.
- Added the class [PaidMessagePriceChanged](/bots/api/types/paidmessagepricechanged.md) and the field *paid_message_price_changed* to the class [Message](/bots/api/types/message.md), describing a service message about a price change for paid messages sent to the chat.
- Added the field *paid_star_count* to the class [Message](/bots/api/types/message.md), containing the number of [Telegram Stars](https://telegram.org/blog/telegram-stars) that were paid to send the message.

#### February 12, 2025

**Bot API 8.3**

- Added the parameter *chat_id* to the method [sendGift](/bots/api/methods/sendgift.md), allowing bots to send gifts to channel chats.
- Added the field *can_send_gift* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the class [TransactionPartnerChat](/bots/api/types/transactionpartnerchat.md) describing transactions with chats.
- Added the fields *cover* and *start_timestamp* to the class [Video](/bots/api/types/video.md), containing a message-specific cover and a start timestamp for the video.
- Added the parameters *cover* and *start_timestamp* to the method [sendVideo](/bots/api/methods/sendvideo.md), allowing bots to specify a cover and a start timestamp for the videos they send.
- Added the fields *cover* and *start_timestamp* to the classes [InputMediaVideo](/bots/api/types/inputmediavideo.md) and [InputPaidMediaVideo](/bots/api/types/inputpaidmediavideo.md), allowing bots to edit video cover and start timestamp and specify them for videos in albums and paid media.
- Added the parameter *video_start_timestamp* to the methods [forwardMessage](/bots/api/methods/forwardmessage.md) and  [copyMessage](/bots/api/methods/copymessage.md), allowing bots to change the start timestamp for forwarded and copied videos.
- Allowed to add reactions to most types of service messages.

#### January 1, 2025

**Bot API 8.2**

- Added the methods [verifyUser](/bots/api/methods/verifyuser.md), [verifyChat](/bots/api/methods/verifychat.md), [removeUserVerification](/bots/api/methods/removeuserverification.md) and [removeChatVerification](/bots/api/methods/removechatverification.md), allowing bots to manage [verifications on behalf of an organization](https://telegram.org/verify#third-party-verification).
- Added the field *upgrade_star_count* to the class [Gift](/bots/api/types/gift.md).
- Added the parameter *pay_for_upgrade* to the method [sendGift](/bots/api/methods/sendgift.md).
- Removed the field *hide_url* from the class [InlineQueryResultArticle](/bots/api/types/inlinequeryresultarticle.md). Pass an empty string as *url* instead.

### 2024

#### December 4, 2024

**Bot API 8.1**

- Added the field *nanostar_amount* to the class [StarTransaction](/bots/api/types/startransaction.md).
- Added the class [TransactionPartnerAffiliateProgram](/bots/api/types/transactionpartneraffiliateprogram.md) for transactions pertaining to incoming affiliate commissions.
- Added the class [AffiliateInfo](/bots/api/types/affiliateinfo.md) and the field *affiliate* to the class [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md), allowing bots to identify the relevant affiliate in transactions with an affiliate commission.

#### November 17, 2024

**Bot API 8.0**

> Bot API 8.0 introduces **10 powerful new features** for Mini Apps - including the ability to enter [full-screen mode](https://telegram.org/blog/fullscreen-miniapps-and-more#full-screen-mode), launch from [home screen shortcuts](https://telegram.org/blog/fullscreen-miniapps-and-more#home-screen-shortcuts), offer [subscription plans](https://telegram.org/blog/fullscreen-miniapps-and-more#subscription-plans) and more. Check out all the details in our dedicated [blog](https://telegram.org/blog/fullscreen-miniapps-and-more) and Mini App [documentation](/bots/webapps.md).

**Star Subscriptions**

- Bots now support **paid subscriptions** powered by [Telegram Stars](https://telegram.org/blog/telegram-stars) - **monetizing their efforts** with multiple tiers of content and features.
- Added the parameter *subscription_period* to the method [createInvoiceLink](/bots/api/methods/createinvoicelink.md) to support the creation of links that are billed periodically.
- Added the parameter *business_connection_id* to the method [createInvoiceLink](/bots/api/methods/createinvoicelink.md) to support the creation of invoice links on behalf of business accounts.
- Added the fields *subscription_expiration_date*, *is_recurring* and *is_first_recurring* to the class [SuccessfulPayment](/bots/api/types/successfulpayment.md).
- Added the method [editUserStarSubscription](/bots/api/methods/edituserstarsubscription.md).
- Added the field *subscription_period* to the class [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md).

**Full-screen Mode**

- Mini Apps are now able to [become full-screen](https://telegram.org/blog/fullscreen-miniapps-and-more#full-screen-mode) in both portrait and **landscape mode** - allowing them to host **more games**, play **widescreen media** and support **immersive** user experiences.
- Added the methods *requestFullscreen* and *exitFullscreen* to the class [WebApp](/bots/webapps.md#initializing-mini-apps) to toggle full-screen mode.
- Added the fields *safeAreaInset* and *contentSafeAreaInset* to the class [WebApp](/bots/webapps.md#initializing-mini-apps), allowing Mini Apps to ensure that their content properly respects the device's safe area margins.
- Further added the fields *isActive* and *isFullscreen* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the [events](/bots/webapps.md#events-available-for-mini-apps) *activated*, *deactivated*, *safeAreaChanged*, *contentSafeAreaChanged*, *fullscreenChanged* and *fullscreenFailed* for Mini Apps.

**Homescreen Shortcuts**

- Mini Apps can now be accessed via [direct shortcuts](https://telegram.org/blog/fullscreen-miniapps-and-more#home-screen-shortcuts) added to the **home screen** of mobile devices.
- Added the method *addToHomeScreen* to the class [WebApp](/bots/webapps.md#initializing-mini-apps) to create a shortcut for users to add to their home screens.
- Added the method *checkHomeScreenStatus* to the class [WebApp](/bots/webapps.md#initializing-mini-apps) to determine the status and support of the home screen shortcut for the Mini App on the current device.
- Added the [events](/bots/webapps.md#events-available-for-mini-apps) *homeScreenAdded* and *homeScreenChecked* for Mini Apps.

**Emoji Status**

- Mini Apps can now prompt users to set their [emoji status](https://telegram.org/blog/fullscreen-miniapps-and-more#emoji-statuses-from-apps) - or request access to later sync it automatically with in-game badges, third-party APIs and more.
- Added the method [setUserEmojiStatus](/bots/api/methods/setuseremojistatus.md). The user must allow the bot to manage their emoji status.
- Added the method *setEmojiStatus* to the class [WebApp](/bots/webapps.md#initializing-mini-apps) to let users manually confirm a custom emoji as their new status via a native dialog.
- Added the method *requestEmojiStatusAccess* to the class [WebApp](/bots/webapps.md#initializing-mini-apps) for obtaining permission to later update a user's emoji status via the Bot API method [setUserEmojiStatus](/bots/api/methods/setuseremojistatus.md).
- Added the [events](/bots/webapps.md#events-available-for-mini-apps) *emojiStatusSet*, *emojiStatusFailed* and *emojiStatusAccessRequested* for Mini Apps.

**Media Sharing and File Downloads**

- Users can now [share media](https://telegram.org/blog/fullscreen-miniapps-and-more#media-sharing) directly from Mini Apps - sending **referral codes**, custom memes, artwork and more to **any chat** or posting them [as a story](https://telegram.org/blog/w3-browser-mini-app-store#sharing-from-mini-apps-to-stories).
- Added the class [PreparedInlineMessage](/bots/api/types/preparedinlinemessage.md) and the method [savePreparedInlineMessage](/bots/api/methods/savepreparedinlinemessage.md), allowing bots to suggest users to send a specific message from a Mini App via the method [shareMessage](/bots/webapps.md#initializing-mini-apps).
- Added the method *shareMessage* to the class [WebApp](/bots/webapps.md#initializing-mini-apps) to share media from Mini Apps to Telegram chats.
- Added the method *downloadFile* to the class [WebApp](/bots/webapps.md#initializing-mini-apps), introducing support for a **native popup** that prompts users to download files from the Mini App.
- Added the [events](/bots/webapps.md#events-available-for-mini-apps) *shareMessageSent*, *shareMessageFailed* and *fileDownloadRequested* for Mini Apps.

**Geolocation Access**

- Mini Apps can now request [geolocation access](https://telegram.org/blog/fullscreen-miniapps-and-more#geolocation-access) to users, allowing them to build virtually any location-based service, from **games** with dynamic points of interest to **interactive maps** for events.
- Added the field *LocationManager* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the [events](/bots/webapps.md#events-available-for-mini-apps) *locationManagerUpdated* and *locationRequested* for Mini Apps.

**Device Motion Tracking**

- Mini Apps can now track detailed [device motion data](https://telegram.org/blog/fullscreen-miniapps-and-more#device-motion-tracking), allowing them to implement better productivity tools, immersive **VR experiences** and more.
- Added the fields *isOrientationLocked*, *Accelerometer*, *DeviceOrientation* and *Gyroscope* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the methods *lockOrientation* and *unlockOrientation* to the class [WebApp](/bots/webapps.md#initializing-mini-apps) to control the screen orientation.
- Added the [events](/bots/webapps.md#events-available-for-mini-apps) *accelerometerStarted*, *accelerometerStopped*, *accelerometerChanged*, *accelerometerFailed*, *deviceOrientationStarted*, *deviceOrientationStopped*, *deviceOrientationChanged*, *deviceOrientationFailed*, *gyroscopeStarted*, *gyroscopeStopped*, *gyroscopeChanged*, *gyroscopeFailed* for Mini Apps.

**Gifts**

- Bots can now send [Paid Gifts](https://telegram.org/blog/gifts-verification-platform#gifts) to users in exchange for Telegram Stars.
- Added the classes [Gift](/bots/api/types/gift.md) and [Gifts](/bots/api/types/gifts.md) and the method [getAvailableGifts](/bots/api/methods/getavailablegifts.md), allowing bots to get all gifts available for sending.
- Added the method [sendGift](/bots/api/methods/sendgift.md), allowing bots to send gifts to users.
- Added the field *gift* to the class [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md).

**Loading Screen Customization**

- Mini Apps can customize their loading screen, adding **their own icon** and **specific colors** for light and dark themes.
- You can access these customization settings in [@BotFather](https://t.me/botfather) via */mybots > Select Bot > Bot Settings > Configure Mini App > Enable Mini App*

**Hardware-specific Optimizations**

- Mini Apps running on Android can now receive [basic information](/bots/webapps.md#additional-data-in-user-agent) about a device's processing hardware, allowing them to **optimize user experience** based on the device's capabilities.
- This information includes the OS, App and SDK's respective versions as well as the device's model and performance class.

** General **

- Added the field *photo_url* to the class [WebAppUser](/bots/webapps.md#webappuser) for all bots, allowing Mini Apps to access a user's profile photo if their privacy settings allow for it.
- Third parties (e.g., Mini App builders) that receive or process data on behalf of Mini Apps are now able to [validate it](/bots/webapps.md#validating-data-for-third-party-use) without knowing the App's [bot token](/bots/tutorial.md#obtain-your-bot-token).
- Debugging [options](/bots/webapps.md#debug-mode-for-mini-apps) have been expanded to include full support for **iOS devices**. You can use these tools to find app-specific issues in your Mini App.

-----

>**⚠️ WARNING! ⚠️**
Starting December 1, 2024 messages with video that are sent, copied or forwarded to groups and channels with a sufficiently large audience can be automatically scheduled by the server until the respective video is reencoded. Such messages will have 0 as their message identifier and can't be used before they are actually sent.

#### October 31, 2024

**Bot API 7.11**

- Added the class [CopyTextButton](/bots/api/types/copytextbutton.md) and the field *copy_text* in the class [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md) allowing bots to send and receive inline buttons that copy arbitrary text.
- Added the parameter *allow_paid_broadcast* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendPaidMedia](/bots/api/methods/sendpaidmedia.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendPoll](/bots/api/methods/sendpoll.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [sendGame](/bots/api/methods/sendgame.md), [sendMediaGroup](/bots/api/methods/sendmediagroup.md) and [copyMessage](/bots/api/methods/copymessage.md).
- Added the class [TransactionPartnerTelegramApi](/bots/api/types/transactionpartnertelegramapi.md) for transactions related to paid broadcasted messages.
- Introduced the ability to add media to existing text messages using the method [editMessageMedia](/bots/api/methods/editmessagemedia.md).
- Added support for hashtag and cashtag [entities](/bots/api/types/messageentity.md) with a specified chat username that opens a search for the relevant tag within the specified chat.

-----

>**⚠️ WARNING! ⚠️**
Starting December 1, 2024 messages with video that are sent, copied or forwarded to groups and channels with a sufficiently large audience can be automatically scheduled by the server until the respective video is reencoded. Such messages will have 0 as their message identifier and can't be used before they are actually sent.

#### September 6, 2024

**Bot API 7.10**

- Added updates about purchased paid media, represented by the class [PaidMediaPurchased](/bots/api/types/paidmediapurchased.md) and the field *purchased_paid_media* in the class [Update](/bots/api/types/update.md).
- Added the ability to specify a payload in [sendPaidMedia](/bots/api/methods/sendpaidmedia.md) that is received back by the bot in [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md) and *purchased_paid_media* updates.
- Added the field *prize_star_count* to the classes [GiveawayCreated](/bots/api/types/giveawaycreated.md), [Giveaway](/bots/api/types/giveaway.md), [GiveawayWinners](/bots/api/types/giveawaywinners.md) and [ChatBoostSourceGiveaway](/bots/api/types/chatboostsourcegiveaway.md).
- Added the field *is_star_giveaway* to the class [GiveawayCompleted](/bots/api/types/giveawaycompleted.md).
- Added the field *SecondaryButton* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the event *secondaryButtonClicked* for Mini Apps.
- Added the field *bottomBarColor* and the method *setBottomBarColor* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the field *bottom_bar_bg_color* to the class [ThemeParams](/bots/webapps.md#themeparams).

#### August 14, 2024

**Bot API 7.9**

- Added support for [Super Channels](https://telegram.org/blog/superchannels-star-reactions-subscriptions#super-channels), allowing received channel messages to have users or other channels as their senders.
- Added the ability to send paid media to any chat.
- Added the parameter *business_connection_id* to the method [sendPaidMedia](/bots/api/methods/sendpaidmedia.md), allowing bots to send paid media on behalf of a business account.
- Added the field *paid_media* to the class [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md) for transactions involving paid media.
- Added the fields *subscription_period* and *subscription_price* to the class [ChatInviteLink](/bots/api/types/chatinvitelink.md).
- Added the method [createChatSubscriptionInviteLink](/bots/api/methods/createchatsubscriptioninvitelink.md), allowing bots to create subscription invite links.
- Added the method [editChatSubscriptionInviteLink](/bots/api/methods/editchatsubscriptioninvitelink.md), allowing bots to edit the *name* of subscription invite links.
- Added the field *until_date* to the class [ChatMemberMember](/bots/api/types/chatmembermember.md) for members with an active subscription.
- Added support for paid reactions and the class [ReactionTypePaid](/bots/api/types/reactiontypepaid.md).

#### July 31, 2024

**Bot API 7.8**

- Added the option for bots to set a [Main Mini App](/bots/webapps.md#launching-the-main-mini-app), which can be previewed and launched directly from a button in the bot's profile or a link.
- Added the method *shareToStory* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the field *has_main_web_app* to the class [User](/bots/api/types/user.md), which is returned in the response to [getMe](/bots/api/methods/getme.md).
- Added the parameter *business_connection_id* to the methods [pinChatMessage](/bots/api/methods/pinchatmessage.md) and [unpinChatMessage](/bots/api/methods/unpinchatmessage.md), allowing bots to manage pinned messages on behalf of a business account.

#### July 7, 2024

**Bot API 7.7**

- Added the class [RefundedPayment](/bots/api/types/refundedpayment.md), containing information about a refunded payment.
- Added the field *refunded_payment* to the class [Message](/bots/api/types/message.md), describing a service message about a refunded payment.
- Added the field *isVerticalSwipesEnabled* and the methods *enableVerticalSwipes*, *disableVerticalSwipes* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the [event](/bots/webapps.md#events-available-for-mini-apps) *scanQrPopupClosed* for Mini Apps.

#### July 1, 2024

**Bot API 7.6**

- Added the classes [PaidMedia](/bots/api/types/paidmedia.md), [PaidMediaInfo](/bots/api/types/paidmediainfo.md), [PaidMediaPreview](/bots/api/types/paidmediapreview.md), [PaidMediaPhoto](/bots/api/types/paidmediaphoto.md) and [PaidMediaVideo](/bots/api/types/paidmediavideo.md), containing information about paid media.
- Added the method [sendPaidMedia](/bots/api/methods/sendpaidmedia.md) and the classes [InputPaidMedia](/bots/api/types/inputpaidmedia.md), [InputPaidMediaPhoto](/bots/api/types/inputpaidmediaphoto.md) and [InputPaidMediaVideo](/bots/api/types/inputpaidmediavideo.md), to support sending paid media.
- Documented that the methods [copyMessage](/bots/api/methods/copymessage.md) and [copyMessages](/bots/api/methods/copymessages.md) cannot be used to copy paid media.
- Added the field *can_send_paid_media* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the field *paid_media* to the classes [Message](/bots/api/types/message.md) and [ExternalReplyInfo](/bots/api/types/externalreplyinfo.md).
- Added the class [TransactionPartnerTelegramAds](/bots/api/types/transactionpartnertelegramads.md), containing information about Telegram Star transactions involving the Telegram Ads Platform.
- Added the field *invoice_payload* to the class [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md), containing the bot-specified invoice payload.
- Changed the default opening mode for [Direct Link Mini Apps](/bots/webapps.md#direct-link-mini-apps).
- Added support for launching Web Apps via `t.me` link in the class [MenuButtonWebApp](/bots/api/types/menubuttonwebapp.md).
- Added the field *section_separator_color* to the class [ThemeParams](/bots/webapps.md#themeparams).

#### June 18, 2024

**Bot API 7.5**

- Added the classes [StarTransactions](/bots/api/types/startransactions.md), [StarTransaction](/bots/api/types/startransaction.md), [TransactionPartner](/bots/api/types/transactionpartner.md) and [RevenueWithdrawalState](/bots/api/types/revenuewithdrawalstate.md), containing information about Telegram Star transactions involving the bot.
- Added the method [getStarTransactions](/bots/api/methods/getstartransactions.md) that can be used to get the list of all Telegram Star transactions for the bot.
- Added support for *callback* buttons in [InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) for messages sent on behalf of a business account.
- Added support for callback queries originating from a message sent on behalf of a business account.
- Added the parameter *business_connection_id* to the methods [editMessageText](/bots/api/methods/editmessagetext.md), [editMessageMedia](/bots/api/methods/editmessagemedia.md), [editMessageCaption](/bots/api/methods/editmessagecaption.md), [editMessageLiveLocation](/bots/api/methods/editmessagelivelocation.md), [stopMessageLiveLocation](/bots/api/methods/stopmessagelivelocation.md) and [editMessageReplyMarkup](/bots/api/methods/editmessagereplymarkup.md), allowing the bot to edit business messages.
- Added the parameter *business_connection_id* to the method [stopPoll](/bots/api/methods/stoppoll.md), allowing the bot to stop polls it sent on behalf of a business account.

#### May 28, 2024

**Bot API 7.4**

- Added support for payments in [Telegram Stars](https://t.me/BotNews/90) by introducing the new currency "XTR".
- The parameter *provider_token* of the methods [sendInvoice](/bots/api/methods/sendinvoice.md) and [createInvoiceLink](/bots/api/methods/createinvoicelink.md) must be omitted for payments in [Telegram Stars](https://t.me/BotNews/90).
- The field *provider_token* in the class [InputInvoiceMessageContent](/bots/api/types/inputinvoicemessagecontent.md) must be omitted for payments in [Telegram Stars](https://t.me/BotNews/90).
- Added the method [refundStarPayment](/bots/api/methods/refundstarpayment.md).
- Added the field *effect_id* to the class [Message](/bots/api/types/message.md).
- Added the parameter *message_effect_id* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendPoll](/bots/api/methods/sendpoll.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [sendGame](/bots/api/methods/sendgame.md), and [sendMediaGroup](/bots/api/methods/sendmediagroup.md).
- Added the field *show_caption_above_media* to the classes [Message](/bots/api/types/message.md), [InputMediaAnimation](/bots/api/types/inputmediaanimation.md), [InputMediaPhoto](/bots/api/types/inputmediaphoto.md), [InputMediaVideo](/bots/api/types/inputmediavideo.md), [InlineQueryResultGif](/bots/api/types/inlinequeryresultgif.md), [InlineQueryResultMpeg4Gif](/bots/api/types/inlinequeryresultmpeg4gif.md), [InlineQueryResultPhoto](/bots/api/types/inlinequeryresultphoto.md), [InlineQueryResultVideo](/bots/api/types/inlinequeryresultvideo.md), [InlineQueryResultCachedGif](/bots/api/types/inlinequeryresultcachedgif.md), [InlineQueryResultCachedMpeg4Gif](/bots/api/types/inlinequeryresultcachedmpeg4gif.md), [InlineQueryResultCachedPhoto](/bots/api/types/inlinequeryresultcachedphoto.md), and [InlineQueryResultCachedVideo](/bots/api/types/inlinequeryresultcachedvideo.md).
- Added the parameter *show_caption_above_media* to the methods [sendAnimation](/bots/api/methods/sendanimation.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [copyMessage](/bots/api/methods/copymessage.md), and [editMessageCaption](/bots/api/methods/editmessagecaption.md).
- Added support for "expandable_blockquote" entities in received messages.
- Added support for "expandable_blockquote" entity parsing in "MarkdownV2" and "HTML" parse modes.
- Allowed to explicitly specify "expandable_blockquote" entities in formatted texts.

#### May 6, 2024

**Bot API 7.3**

- Added support for [InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) with *url*, *login_url*, and *callback_game* buttons for messages sent on behalf of a business account.
- Added the field *via_join_request* to the class [ChatMemberUpdated](/bots/api/types/chatmemberupdated.md).
- Added support for live locations that can be edited indefinitely, allowing 0x7FFFFFFF to be used as *live_period*.
- Added the parameter *live_period* to the method [editMessageLiveLocation](/bots/api/methods/editmessagelivelocation.md).
- Added the field *question_entities* to the class [Poll](/bots/api/types/poll.md).
- Added the field *text_entities* to the class [PollOption](/bots/api/types/polloption.md).
- Added the parameters *question_parse_mode* and *question_entities* to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the class [InputPollOption](/bots/api/types/inputpolloption.md) and changed the type of the parameter *options* in the method [sendPoll](/bots/api/methods/sendpoll.md) to Array of [InputPollOption](/bots/api/types/inputpolloption.md).
- Added the classes [ChatBackground](/bots/api/types/chatbackground.md), [BackgroundType](/bots/api/types/backgroundtype.md), [BackgroundFill](/bots/api/types/backgroundfill.md) and the field *chat_background_set* of type [ChatBackground](/bots/api/types/chatbackground.md) to the class [Message](/bots/api/types/message.md), describing service messages about background changes.
- Split out the class [ChatFullInfo](/bots/api/types/chatfullinfo.md) from the class [Chat](/bots/api/types/chat.md) and changed the return type of the method [getChat](/bots/api/methods/getchat.md) to [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Added the field *max_reaction_count* to the class [ChatFullInfo](/bots/api/types/chatfullinfo.md).
- Documented that .MP3 and .M4A files can be used as voice messages.

#### March 31, 2024

**Bot API 7.2**

**Integration with Business Accounts**

- Added the class [BusinessConnection](/bots/api/types/businessconnection.md) and updates about the connection or disconnection of the bot to a business account, represented by the field *business_connection* in the class [Update](/bots/api/types/update.md).
- Added updates about new messages in a business account connected to the bot, represented by the field *business_message* in the class [Update](/bots/api/types/update.md).
- Added updates about message edits in a business account connected to the bot, represented by the field *edited_business_message* in the class [Update](/bots/api/types/update.md).
- Added updates about message deletion in a business account connected to the bot, represented by the class [BusinessMessagesDeleted](/bots/api/types/businessmessagesdeleted.md) and the field *deleted_business_messages* in the class [Update](/bots/api/types/update.md).
- Added the method [getBusinessConnection](/bots/api/methods/getbusinessconnection.md).

**Working on Behalf of Business Accounts**

- Added the parameter *business_connection_id* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendPoll](/bots/api/methods/sendpoll.md), [sendDice](/bots/api/methods/senddice.md), [sendGame](/bots/api/methods/sendgame.md), and [sendMediaGroup](/bots/api/methods/sendmediagroup.md).
- Added the parameter *business_connection_id* to the method [sendChatAction](/bots/api/methods/sendchataction.md).
- Added the field *business_connection_id* to the class [Message](/bots/api/types/message.md).
- Added the field *sender_business_bot* to the class [Message](/bots/api/types/message.md).

**Information about Business Accounts**

- Added the class [BusinessIntro](/bots/api/types/businessintro.md) and the field *business_intro* to the class [Chat](/bots/api/types/chat.md).
- Added the class [BusinessLocation](/bots/api/types/businesslocation.md) and the field *business_location* to the class [Chat](/bots/api/types/chat.md).
- Added the classes [BusinessOpeningHours](/bots/api/types/businessopeninghours.md) and [BusinessOpeningHoursInterval](/bots/api/types/businessopeninghoursinterval.md) and the field *business_opening_hours* to the class [Chat](/bots/api/types/chat.md).

**Mixed-Format Sticker Packs**

- Removed the fields *is_animated* and *is_video* from the class [StickerSet](/bots/api/types/stickerset.md).
- Added the field *format* to the class [InputSticker](/bots/api/types/inputsticker.md).
- Removed the parameter *sticker_format* from the method [createNewStickerSet](/bots/api/methods/createnewstickerset.md).
- Added the parameter *format* to the method [setStickerSetThumbnail](/bots/api/methods/setstickersetthumbnail.md).
- Increased the maximum number of stickers in any regular and mask sticker set to 120.
- Allowed to upload .WEBM stickers using [SendSticker](/bots/api/methods/sendsticker.md).

**Request Chat Improvements**

- Added the fields *request_name*, *request_username*, and *request_photo* to the class [KeyboardButtonRequestUsers](/bots/api/types/keyboardbuttonrequestusers.md).
- Added the fields *request_title*, *request_username*, and *request_photo* to the class [KeyboardButtonRequestChat](/bots/api/types/keyboardbuttonrequestchat.md).
- Added the class *SharedUser* and replaced the field *user_ids* in the class [UsersShared](/bots/api/types/usersshared.md) with the field *users*.
- Added the fields *title*, *username*, and *photo* to the class [ChatShared](/bots/api/types/chatshared.md).

**Other Changes**

- Added the field *is_from_offline* to the class [Message](/bots/api/types/message.md).
- Added the field *can_connect_to_business* to the class [User](/bots/api/types/user.md).
- Added the field *personal_chat* to the class [Chat](/bots/api/types/chat.md).
- Added the method [replaceStickerInSet](/bots/api/methods/replacestickerinset.md),
- Added the class [Birthdate](/bots/api/types/birthdate.md) and the field *birthdate* to the class [Chat](/bots/api/types/chat.md).
- Added the field *BiometricManager* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).

#### February 16, 2024

**Bot API 7.1**

- Added support for the administrator rights *can_post_stories*, *can_edit_stories*, *can_delete_stories* in supergroups.
- Added the class [ChatBoostAdded](/bots/api/types/chatboostadded.md) and the field *boost_added* to the class [Message](/bots/api/types/message.md) for service messages about a user boosting a chat.
- Added the field *sender_boost_count* to the class [Message](/bots/api/types/message.md).
- Added the field *reply_to_story* to the class [Message](/bots/api/types/message.md).
- Added the fields *chat* and *id* to the class [Story](/bots/api/types/story.md).
- Added the field *unrestrict_boost_count* to the class [Chat](/bots/api/types/chat.md).
- Added the field *custom_emoji_sticker_set_name* to the class [Chat](/bots/api/types/chat.md).

### 2023

#### December 29, 2023

**Bot API 7.0**

**Reactions**

- Added the classes [ReactionTypeEmoji](/bots/api/types/reactiontypeemoji.md) and [ReactionTypeCustomEmoji](/bots/api/types/reactiontypecustomemoji.md) representing different types of reaction.
- Added updates about a reaction change on a message with non-anonymous reactions, represented by the class [MessageReactionUpdated](/bots/api/types/messagereactionupdated.md) and the field *message_reaction* in the class [Update](/bots/api/types/update.md). The bot must explicitly allow the update to receive it.
- Added updates about reaction changes on a message with anonymous reactions, represented by the class [MessageReactionCountUpdated](/bots/api/types/messagereactioncountupdated.md) and the field *message_reaction_count* in the class [Update](/bots/api/types/update.md). The bot must explicitly allow the update to receive it.
- Added the method [setMessageReaction](/bots/api/methods/setmessagereaction.md) that allows bots to react to messages.
- Added the field *available_reactions* to the class [Chat](/bots/api/types/chat.md).

**Replies 2.0**

- Added the ability to reply to messages in other chats or forum topics.
- Added the class [ExternalReplyInfo](/bots/api/types/externalreplyinfo.md) and the field *external_reply* of type [ExternalReplyInfo](/bots/api/types/externalreplyinfo.md) to the class [Message](/bots/api/types/message.md), containing information about a message that is replied to by the current message, but can be from another chat or forum topic.
- Added the ability to quote a part of the replied message.
- Added the class [TextQuote](/bots/api/types/textquote.md) and the field *quote* of type [TextQuote](/bots/api/types/textquote.md) to the class *Message*, which contains the part of the replied message text or caption that is quoted in the current message.
- Added the class [ReplyParameters](/bots/api/types/replyparameters.md) and replaced parameters *reply_to_message_id* and *allow_sending_without_reply* in the methods [copyMessage](/bots/api/methods/copymessage.md), [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendPoll](/bots/api/methods/sendpoll.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [sendGame](/bots/api/methods/sendgame.md), and [sendMediaGroup](/bots/api/methods/sendmediagroup.md) with the field *reply_parameters* of type [ReplyParameters](/bots/api/types/replyparameters.md).

**Link Preview Customization**

- Allowed to explicitly specify the URL that will be used for link preview generation in outgoing text messages.
- Allowed to position link previews above the message text.
- Allowed to choose media size in link previews.
- Added the class [LinkPreviewOptions](/bots/api/types/linkpreviewoptions.md) and replaced the parameter *disable_web_page_preview* with *link_preview_options* in the methods [sendMessage](/bots/api/methods/sendmessage.md) and [editMessageText](/bots/api/methods/editmessagetext.md).
- Replaced the field *disable_web_page_preview* with *link_preview_options* in the class [InputTextMessageContent](/bots/api/types/inputtextmessagecontent.md).
- Added the field *link_preview_options* to the class [Message](/bots/api/types/message.md) with information about the link preview options used to send the message.

**Block Quotation**

- Added support for "blockquote" entities in received messages.
- Added support for "blockquote" entity parsing in "MarkdownV2" and "HTML" parse modes.
- Allowed to explicitly specify "blockquote" entities in formatted texts.

**Multiple Message Actions**

- Added the method [deleteMessages](/bots/api/methods/deletemessages.md) to allow the deletion of multiple messages in a single request.
- Added the method [forwardMessages](/bots/api/methods/forwardmessages.md) for forwarding of multiple messages in a single request.
- Added the method [copyMessages](/bots/api/methods/copymessages.md) for copying of multiple messages in a single request.

**Request for multiple users**

- Renamed the class *KeyboardButtonRequestUser* to [KeyboardButtonRequestUsers](/bots/api/types/keyboardbuttonrequestusers.md) and added the field *max_quantity* to it.
- Renamed the field *request_user* in the class [KeyboardButton](/bots/api/types/keyboardbutton.md) to *request_users*. The old name will still work for backward compatibility.
- Added the class [UsersShared](/bots/api/types/usersshared.md).
- Replaced the field *user_shared* in the class [Message](/bots/api/types/message.md) with the field *users_shared*.

**Chat Boost**

- Added updates about chat boost changes, represented by the classes [ChatBoostUpdated](/bots/api/types/chatboostupdated.md) and [ChatBoostRemoved](/bots/api/types/chatboostremoved.md) and the fields *chat_boost* and *removed_chat_boost* in the class [Update](/bots/api/types/update.md). The bot must be an administrator in the chat to receive these updates.
- Added the classes [ChatBoostSourcePremium](/bots/api/types/chatboostsourcepremium.md), [ChatBoostSourceGiftCode](/bots/api/types/chatboostsourcegiftcode.md) and [ChatBoostSourceGiveaway](/bots/api/types/chatboostsourcegiveaway.md), representing different sources of a chat boost.
- Added the method [getUserChatBoosts](/bots/api/methods/getuserchatboosts.md) for obtaining the list of all active boosts a user has contributed to a chat.

**Giveaway**

- Added the class [Giveaway](/bots/api/types/giveaway.md) and the field *giveaway* to the class [Message](/bots/api/types/message.md) for messages about scheduled giveaways.
- Added the class [GiveawayCreated](/bots/api/types/giveawaycreated.md) and the field *giveaway_created* to the class [Message](/bots/api/types/message.md) for service messages about the creation of a scheduled giveaway.
- Added the class [GiveawayWinners](/bots/api/types/giveawaywinners.md) and the field *giveaway_winners* to the class [Message](/bots/api/types/message.md) for messages about the completion of a giveaway with public winners.
- Added the class [GiveawayCompleted](/bots/api/types/giveawaycompleted.md) and the field *giveaway_completed* to the class [Message](/bots/api/types/message.md) for service messages about the completion of a giveaway without public winners.

**Web App Changes**

- Added the field *SettingsButton* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the fields *header_bg_color*, *accent_text_color*, *section_bg_color*, *section_header_text_color*, *subtitle_text_color*, *destructive_text_color* to the class [ThemeParams](/bots/webapps.md#themeparams).
- Web Apps no longer close when the method *WebApp.openTelegramLink* is called.

**Other Changes**

- Added support for the fields *emoji_status_custom_emoji_id* and *emoji_status_expiration_date* in the class [Chat](/bots/api/types/chat.md) for non-private chats.
- Added the fields *accent_color_id*, *background_custom_emoji_id*, *profile_accent_color_id*, and *profile_background_custom_emoji_id* to the class [Chat](/bots/api/types/chat.md).
- Added the field *has_visible_history* to the class [Chat](/bots/api/types/chat.md).
- Added the class [MessageOrigin](/bots/api/types/messageorigin.md) and replaced the fields *forward_from*, *forward_from_chat*, *forward_from_message_id*, *forward_signature*, *forward_sender_name*, and *forward_date* with the field *forward_origin* of type [MessageOrigin](/bots/api/types/messageorigin.md) in the class [Message](/bots/api/types/message.md).
- Improved documentation for the field *message* of the class [callbackQuery](/bots/api/types/callbackquery.md) and the field *pinned_message* of the class [Message](/bots/api/types/message.md) by adding the classes [MaybeInaccessibleMessage](/bots/api/types/maybeinaccessiblemessage.md) and [InaccessibleMessage](/bots/api/types/inaccessiblemessage.md).

#### September 22, 2023

**Bot API 6.9**

- Added the new administrator privileges *can_post_stories*, *can_edit_stories* and *can_delete_stories* to the classes [ChatMemberAdministrator](/bots/api/types/chatmemberadministrator.md) and [ChatAdministratorRights](/bots/api/types/chatadministratorrights.md).
- Added the parameters *can_post_stories*, *can_edit_stories* and *can_delete_stories* to the method [promoteChatMember](/bots/api/methods/promotechatmember.md). Currently, bots have no use for these privileges besides assigning them to other administrators.
- Added the ability to set any header color for Web App using the method *setHeaderColor*.
- Added the field *CloudStorage* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added the methods *requestWriteAccess* and *requestContact* to the class [WebApp](/bots/webapps.md#initializing-mini-apps).
- Added Web App events *writeAccessRequested* and *contactRequested*.
- Added the fields *from_request* and *from_attachment_menu* to the class [WriteAccessAllowed](/bots/api/types/writeaccessallowed.md).
- Added the fields *added_to_attachment_menu* and *allows_write_to_pm* to the class [WebAppUser](/bots/webapps.md#webappuser).

#### August 18, 2023

**Bot API 6.8**

- Added the field *story* to the class [Message](/bots/api/types/message.md) for messages with forwarded stories. Currently, it holds no information.
- Added the field *voter_chat* to the class [PollAnswer](/bots/api/types/pollanswer.md), to contain channel chat voters in [Polls](/bots/api/types/poll.md). For backward compatibility, the field *user* in such objects will contain the user 136817688 ([@Channel_Bot](https://t.me/Channel_Bot)).
- Added the field *emoji_status_expiration_date* to the class [Chat](/bots/api/types/chat.md).
- Added the method [unpinAllGeneralForumTopicMessages](/bots/api/methods/unpinallgeneralforumtopicmessages.md).
- Increased to 512 characters the maximum length of the *startapp* parameter in direct Web App links.

#### April 21, 2023

**Bot API 6.7**

- Added support for launching [Web Apps](/bots/webapps.md) from inline query results by replacing the parameters *switch_pm_text* and *switch_pm_parameter* of the method [answerInlineQuery](/bots/api/methods/answerinlinequery.md) with the parameter *button* of type [InlineQueryResultsButton](/bots/api/types/inlinequeryresultsbutton.md).
- Added the field *web_app_name* to the class [WriteAccessAllowed](/bots/api/types/writeaccessallowed.md).
- Added the field *switch_inline_query_chosen_chat* of the type [SwitchInlineQueryChosenChat](/bots/api/types/switchinlinequerychosenchat.md) to the class [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md), which allows bots to switch to inline mode in a chosen chat of the given type.
- Added the field *via_chat_folder_invite_link* to the class [ChatMemberUpdated](/bots/api/types/chatmemberupdated.md).
- Added the ability to set different bot names for different user languages using the method [setMyName](/bots/api/methods/setmyname.md).
- Added the ability to get the current bot name in the given language as the class [BotName](/bots/api/types/botname.md) using the method [getMyName](/bots/api/methods/getmyname.md).
- Added the ability to change bot settings from the bot's profile in official Telegram apps, including the ability to set animated profile photos.
- Added the ability to specify custom emoji entities using [HTML](/bots/api/formatting.md#html-style) and [MarkdownV2](/bots/api/formatting.md#markdownv2-style) formatting options for bots that purchased additional usernames on [Fragment](https://fragment.com).

#### March 9, 2023

**Bot API 6.6**

- Added the ability to set different bot descriptions for different user languages using the method [setMyDescription](/bots/api/methods/setmydescription.md).
- Added the ability to get the current bot description in the given language as the class [BotDescription](/bots/api/types/botdescription.md) using the method [getMyDescription](/bots/api/methods/getmydescription.md).
- Added the ability to set different bot short descriptions for different user languages using the method [setMyShortDescription](/bots/api/methods/setmyshortdescription.md).
- Added the ability to get the current bot short description in the given language as the class [BotShortDescription](/bots/api/types/botshortdescription.md) using the method [getMyShortDescription](/bots/api/methods/getmyshortdescription.md).
- Added the parameter *emoji* to the method [sendSticker](/bots/api/methods/sendsticker.md) to specify an emoji for just uploaded stickers.
- Added support for the creation of custom emoji sticker sets in [createNewStickerSet](/bots/api/methods/createnewstickerset.md).
- Added the parameter *needs_repainting* to the method [createNewStickerSet](/bots/api/methods/createnewstickerset.md) to automatically change the color of emoji based on context (e.g., use text color in messages, accent color in statuses, etc.).
- Added the field *needs_repainting* to the class [Sticker](/bots/api/types/sticker.md).
- Replaced the parameters *png_sticker*, *tgs_sticker*, *webm_sticker*, *emojis* and *mask_position* in the method [addStickerToSet](/bots/api/methods/addstickertoset.md) with the parameter *sticker* of the type [InputSticker](/bots/api/types/inputsticker.md).
- Added support for the creation of sticker sets with multiple initial stickers in [createNewStickerSet](/bots/api/methods/createnewstickerset.md) by replacing the parameters *png_sticker*, *tgs_sticker*, *webm_sticker*, *emojis* and *mask_position* with the parameters *stickers* and *sticker_format*.
- Added support for .WEBP files in [createNewStickerSet](/bots/api/methods/createnewstickerset.md) and [addStickerToSet](/bots/api/methods/addstickertoset.md).
- Added support for .WEBP, .TGS, and .WEBM files in [uploadStickerFile](/bots/api/methods/uploadstickerfile.md) by replacing the parameter *png_sticker* in the method [uploadStickerFile](/bots/api/methods/uploadstickerfile.md) with the parameters *sticker* and *sticker_format*.
- Added the ability to specify search keywords for stickers added to sticker sets.
- Added the method [setCustomEmojiStickerSetThumbnail](/bots/api/methods/setcustomemojistickersetthumbnail.md) for editing the thumbnail of custom emoji sticker sets created by the bot.
- Added the method [setStickerSetTitle](/bots/api/methods/setstickersettitle.md) for editing the title of sticker sets created by the bot.
- Added the method [deleteStickerSet](/bots/api/methods/deletestickerset.md) for complete deletion of a given sticker set that was created by the bot.
- Added the method [setStickerEmojiList](/bots/api/methods/setstickeremojilist.md) for changing the list of emoji associated with a sticker.
- Added the method [setStickerKeywords](/bots/api/methods/setstickerkeywords.md) for changing the search keywords assigned to a sticker.
- Added the method [setStickerMaskPosition](/bots/api/methods/setstickermaskposition.md) for changing the [mask position](/bots/api/types/maskposition.md) of a mask sticker.
- Renamed the field *thumb* in the classes [Animation](/bots/api/types/animation.md), [Audio](/bots/api/types/audio.md), [Document](/bots/api/types/document.md), [Sticker](/bots/api/types/sticker.md), [Video](/bots/api/types/video.md), [VideoNote](/bots/api/types/videonote.md), [InputMediaAnimation](/bots/api/types/inputmediaanimation.md), [InputMediaAudio](/bots/api/types/inputmediaaudio.md), [InputMediaDocument](/bots/api/types/inputmediadocument.md), [InputMediaVideo](/bots/api/types/inputmediavideo.md), [StickerSet](/bots/api/types/stickerset.md) to *thumbnail*.
- Renamed the parameter *thumb* in the methods [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendVideoNote](/bots/api/methods/sendvideonote.md) to *thumbnail*.
- Renamed the method *setStickerSetThumb* to [setStickerSetThumbnail](/bots/api/methods/setstickersetthumbnail.md) and its parameter *thumb* to *thumbnail*.
- Renamed the fields *thumb_url*, *thumb_width*, and *thumb_height* in the classes [InlineQueryResultArticle](/bots/api/types/inlinequeryresultarticle.md), [InlineQueryResultContact](/bots/api/types/inlinequeryresultcontact.md), [InlineQueryResultDocument](/bots/api/types/inlinequeryresultdocument.md), [InlineQueryResultLocation](/bots/api/types/inlinequeryresultlocation.md), and [InlineQueryResultVenue](/bots/api/types/inlinequeryresultvenue.md) to *thumbnail_url*, *thumbnail_width*, and *thumbnail_height* respectively.
- Renamed the field *thumb_url* in the classes [InlineQueryResultPhoto](/bots/api/types/inlinequeryresultphoto.md) and [InlineQueryResultVideo](/bots/api/types/inlinequeryresultvideo.md) to *thumbnail_url*.
- Renamed the fields *thumb_url* and *thumb_mime_type* in the classes [InlineQueryResultGif](/bots/api/types/inlinequeryresultgif.md), and [InlineQueryResultMpeg4Gif](/bots/api/types/inlinequeryresultmpeg4gif.md) to *thumbnail_url* and *thumbnail_mime_type* respectively.

#### February 3, 2023

**Bot API 6.5**

- Added [requests for users and chats](https://telegram.org/blog/profile-pics-emoji-translations#chat-selection-for-bots) and support for [granular media permissions](https://telegram.org/blog/profile-pics-emoji-translations#granular-media-permissions).
- Added the class [KeyboardButtonRequestUser](/bots/api.md#keyboardbuttonrequestuser) and the field *request_user* to the class [KeyboardButton](/bots/api/types/keyboardbutton.md).
- Added the class [KeyboardButtonRequestChat](/bots/api/types/keyboardbuttonrequestchat.md) and the field *request_chat* to the class [KeyboardButton](/bots/api/types/keyboardbutton.md).
- Added the classes [UserShared](/bots/api.md#usershared), [ChatShared](/bots/api/types/chatshared.md) and the fields *user_shared*, and *chat_shared* to the class [Message](/bots/api/types/message.md).
- Replaced the fields *can_send_media_messages* in the classes [ChatMemberRestricted](/bots/api/types/chatmemberrestricted.md) and [ChatPermissions](/bots/api/types/chatpermissions.md) with separate fields *can_send_audios*, *can_send_documents*, *can_send_photos*, *can_send_videos*, *can_send_video_notes*, and *can_send_voice_notes* for different media types.
- Added the parameter *use_independent_chat_permissions* to the methods [restrictChatMember](/bots/api/methods/restrictchatmember.md) and [setChatPermissions](/bots/api/methods/setchatpermissions.md).
- Added the field *user_chat_id* to the class [ChatJoinRequest](/bots/api/types/chatjoinrequest.md).

### 2022

#### December 30, 2022

**Bot API 6.4**

- Added the field *is_persistent* to the class [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md), allowing to control when the keyboard is shown.
- Added the parameter *has_spoiler* to the methods [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), and [sendAnimation](/bots/api/methods/sendanimation.md).
- Added the field *has_spoiler* to the classes [InputMediaPhoto](/bots/api/types/inputmediaphoto.md), [InputMediaVideo](/bots/api/types/inputmediavideo.md), and [InputMediaAnimation](/bots/api/types/inputmediaanimation.md).
- Added the field *has_media_spoiler* to the class [Message](/bots/api/types/message.md).
- The parameters *name* and *icon_custom_emoji_id* of the method [editForumTopic](/bots/api/methods/editforumtopic.md) are now optional. If they are omitted, the existing values are kept.
- Added the classes [ForumTopicEdited](/bots/api/types/forumtopicedited.md), [GeneralForumTopicHidden](/bots/api/types/generalforumtopichidden.md), [GeneralForumTopicUnhidden](/bots/api/types/generalforumtopicunhidden.md), and [WriteAccessAllowed](/bots/api/types/writeaccessallowed.md) and the fields *forum_topic_edited*, *general_forum_topic_hidden*, *general_forum_topic_unhidden*, and *write_access_allowed* to the class [Message](/bots/api/types/message.md).
- Added the methods [editGeneralForumTopic](/bots/api/methods/editgeneralforumtopic.md), [closeGeneralForumTopic](/bots/api/methods/closegeneralforumtopic.md), [reopenGeneralForumTopic](/bots/api/methods/reopengeneralforumtopic.md), [hideGeneralForumTopic](/bots/api/methods/hidegeneralforumtopic.md), [unhideGeneralForumTopic](/bots/api/methods/unhidegeneralforumtopic.md) for managing the General topic in forums.
- Added the parameter *message_thread_id* to the method [sendChatAction](/bots/api/methods/sendchataction.md) for sending chat actions to a specific message thread or a forum topic.
- Added the field *has_hidden_members* to the class [Chat](/bots/api/types/chat.md). Note that the method [getChatMember](/bots/api/methods/getchatmember.md) is only guaranteed to work if the bot is an administrator in the chat.
- Added the field *has_aggressive_anti_spam_enabled* to the class [Chat](/bots/api/types/chat.md).
- Added Web App events *qrTextReceived* and *clipboardTextReceived*.
- Added the field *platform* to the class [WebApp](/bots/webapps.md#initializing-web-apps).
- Added the methods *showScanQrPopup*, *closeScanQrPopup*, and *readTextFromClipboard* to the class [WebApp](/bots/webapps.md#initializing-web-apps).
- Added the parameter *options* to the method *openLink* of the class [WebApp](/bots/webapps.md#initializing-web-apps).

#### November 5, 2022

**Bot API 6.3**

- Added support for [Topics in Groups](https://telegram.org/blog/topics-in-groups-collectible-usernames#topics-in-groups).
- Added the field *is_forum* to the class [Chat](/bots/api/types/chat.md).
- Added the fields *is_topic_message* and *message_thread_id* to the class [Message](/bots/api/types/message.md) to allow detection of messages belonging to a forum topic and their message thread identifier.
- Added the classes [ForumTopicCreated](/bots/api/types/forumtopiccreated.md), [ForumTopicClosed](/bots/api/types/forumtopicclosed.md), and [ForumTopicReopened](/bots/api/types/forumtopicreopened.md) and the fields *forum_topic_created*, *forum_topic_closed*, and *forum_topic_reopened* to the class [Message](/bots/api/types/message.md). Note that service messages about forum topic creation can't be deleted with the [deleteMessage](/bots/api/methods/deletemessage.md) method.
- Added the field *can_manage_topics* to the classes [ChatAdministratorRights](/bots/api/types/chatadministratorrights.md), [ChatPermissions](/bots/api/types/chatpermissions.md), [ChatMemberAdministrator](/bots/api/types/chatmemberadministrator.md), and [ChatMemberRestricted](/bots/api/types/chatmemberrestricted.md).
- Added the parameter *can_manage_topics* to the method [promoteChatMember](/bots/api/methods/promotechatmember.md).
- Added the methods [createForumTopic](/bots/api/methods/createforumtopic.md), [editForumTopic](/bots/api/methods/editforumtopic.md), [closeForumTopic](/bots/api/methods/closeforumtopic.md), [reopenForumTopic](/bots/api/methods/reopenforumtopic.md), [deleteForumTopic](/bots/api/methods/deleteforumtopic.md), [unpinAllForumTopicMessages](/bots/api/methods/unpinallforumtopicmessages.md), and [getForumTopicIconStickers](/bots/api/methods/getforumtopiciconstickers.md) for forum topic management.
- Added the parameter *message_thread_id* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendPoll](/bots/api/methods/sendpoll.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [sendGame](/bots/api/methods/sendgame.md), [sendMediaGroup](/bots/api/methods/sendmediagroup.md), [copyMessage](/bots/api/methods/copymessage.md), [forwardMessage](/bots/api/methods/forwardmessage.md) to support sending of messages to a forum topic.
- Added support for [Multiple Usernames](https://telegram.org/blog/topics-in-groups-collectible-usernames#collectible-usernames) via the field *active_usernames* in the class [Chat](/bots/api/types/chat.md).
- Added the field *emoji_status_custom_emoji_id* to the class [Chat](/bots/api/types/chat.md).

#### August 12, 2022

**Bot API 6.2**

**Custom Emoji Support**

- Added the [MessageEntity](/bots/api/types/messageentity.md) type "custom_emoji".
- Added the field *custom_emoji_id* to the class [MessageEntity](/bots/api/types/messageentity.md) for "custom_emoji" entities.
- Added the method [getCustomEmojiStickers](/bots/api/methods/getcustomemojistickers.md).
- Added the fields *type* and *custom_emoji_id* to the class [Sticker](/bots/api/types/sticker.md).
- Added the field *sticker_type* to the class [StickerSet](/bots/api/types/stickerset.md), describing the type of stickers in the set.
- The field *contains_masks* has been removed from the documentation of the class [StickerSet](/bots/api/types/stickerset.md). The field is still returned in the object for backward compatibility, but new bots should use the field *sticker_type* instead.
- Added the parameter *sticker_type* to the method [createNewStickerSet](/bots/api/methods/createnewstickerset.md).
- The parameter *contains_masks* has been removed from the documentation of the method [createNewStickerSet](/bots/api/methods/createnewstickerset.md). The parameter will still work for backward compatibility, but new bots should use the parameter *sticker_type* instead.

**Web App Improvements**

- Added the field *isClosingConfirmationEnabled* and the methods *enableClosingConfirmation*, *disableClosingConfirmation*, *showPopup*, *showAlert*, *showConfirm* to the class [WebApp](/bots/webapps.md#initializing-web-apps).
- Added the field *is_premium* to the class [WebAppUser](/bots/webapps.md#webappuser).
- Added the event *popupClosed*.

**Other Changes**

- Added the field *has_restricted_voice_and_video_messages* to the class [Chat](/bots/api/types/chat.md) to support the [new setting](https://telegram.org/blog/custom-emoji#privacy-settings-for-voice-messages).

#### June 20, 2022

**Bot API 6.1**

**Media in Descriptions**

- Added support for photos and videos in the 'What can this bot do?' section (shown on the bot's start screen). Use [BotFather](https://t.me/BotFather) to set up media.

**Web App Improvements**

- Added the fields *version*, *headerColor*, *backgroundColor*, *BackButton*, *HapticFeedback* and the methods *isVersionAtLeast*, *setHeaderColor*, *setBackgroundColor*, *openLink*, *openTelegramLink*, *openInvoice* to the class [WebApp](/bots/webapps.md#initializing-web-apps).
- Added the field *secondary_bg_color* to the class [ThemeParams](/bots/webapps.md#themeparams).
- Added the method *offClick* to the class [MainButton](/bots/webapps.md#mainbutton).
- Added the fields *chat*, *can_send_after* to the class [WebAppInitData](/bots/webapps.md#webappinitdata).
- Added the events *backButtonClicked*, *settingsButtonClicked*, *invoiceClosed*.

**Join Requests & Payments**

- Added the fields *join_to_send_messages* and *join_by_request* to the class [Chat](/bots/api/types/chat.md).
- Added the ability to process join requests which were created [without an invite link](https://telegram.org/blog/700-million-and-premium#join-requests-for-public-groups). Bots will receive a "chat_join_request" update as usual.
- Added the method [createInvoiceLink](/bots/api/methods/createinvoicelink.md) to generate an HTTP link for an invoice.

**Telegram Premium Support** ([more info](https://telegram.org/blog/700-million-and-premium#telegram-premium))

- The maximum value of the field *file_size* in the classes [Animation](/bots/api/types/animation.md), [Audio](/bots/api/types/audio.md), [Document](/bots/api/types/document.md), [Video](/bots/api/types/video.md), [Voice](/bots/api/types/voice.md), and [File](/bots/api/types/file.md) can no longer be stored in a signed 32-bit integer type. This change is necessary to support 4GB files uploaded by [premium accounts](https://telegram.org/blog/700-million-and-premium#telegram-premium).
- Added the field *is_premium* to the class [User](/bots/api/types/user.md).
- Added the field *premium_animation* to the class [Sticker](/bots/api/types/sticker.md).

**Attachment Menu Integration**

- Added the field *added_to_attachment_menu* to the class [User](/bots/api/types/user.md).
- Bots integrated in the attachment menu can now be used in groups, supergroups and channels.
- Added support for t.me links that can be used to select the chat in which the attachment menu with the bot will be opened.

**Other Changes**

- Added the parameter *secret_token* to the method [setWebhook](/bots/api/methods/setwebhook.md).
- As previously announced, only HTTPS links are now allowed in *login_url* inline keyboard buttons.

#### April 16, 2022

**Bot API 6.0**

- Added support for **Web Apps**, see the [detailed manual here](/bots/webapps.md). ([blog announcement](https://telegram.org/blog/notifications-bots))
- Added the class [WebAppInfo](/bots/api/types/webappinfo.md) and the fields *web_app* to the classes [KeyboardButton](/bots/api/types/keyboardbutton.md) and [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md).
- Added the class [SentWebAppMessage](/bots/api/types/sentwebappmessage.md) and the method [answerWebAppQuery](/bots/api/methods/answerwebappquery.md) for sending an answer to a Web App query, which originated from an inline button of the 'web_app' type.
- Added the class [WebAppData](/bots/api/types/webappdata.md) and the field *web_app_data* to the class [Message](/bots/api/types/message.md).
- Added the class [MenuButton](/bots/api/types/menubutton.md) and the methods [setChatMenuButton](/bots/api/methods/setchatmenubutton.md) and [getChatMenuButton](/bots/api/methods/getchatmenubutton.md) for managing the behavior of the bot's menu button in private chats.
- Added the class [ChatAdministratorRights](/bots/api/types/chatadministratorrights.md) and the methods [setMyDefaultAdministratorRights](/bots/api/methods/setmydefaultadministratorrights.md) and [getMyDefaultAdministratorRights](/bots/api/methods/getmydefaultadministratorrights.md) for managing the bot's default administrator rights.
- Added support for t.me links that can be used to add the bot to groups and channels as an administrator.
- Added the field *last_synchronization_error_date* to the class [WebhookInfo](/bots/api/types/webhookinfo.md).
- Renamed the field *can_manage_voice_chats* to *can_manage_video_chats* in the class [ChatMemberAdministrator](/bots/api/types/chatmemberadministrator.md). The old field will remain temporarily available.
- Renamed the parameter *can_manage_voice_chats* to *can_manage_video_chats* in the method [promoteChatMember](/bots/api/methods/promotechatmember.md). The old parameter will remain temporarily available.
- Renamed the fields *voice_chat_scheduled*, *voice_chat_started*, *voice_chat_ended*, and *voice_chat_participants_invited* to *video_chat_scheduled*, *video_chat_started*, *video_chat_ended*, and *video_chat_participants_invited* in the class [Message](/bots/api/types/message.md). The old fields will remain temporarily available.

-----

>**⚠️ WARNING! ⚠️**
After the next update, only HTTPS links will be allowed in *login_url* inline keyboard buttons.

-----

#### January 31, 2022

**Bot API 5.7**

- Added support for [Video Stickers](https://telegram.org/blog/video-stickers-better-reactions).
- Added the field *is_video* to the classes [Sticker](/bots/api/types/sticker.md) and [StickerSet](/bots/api/types/stickerset.md).
- Added the parameter *webm_sticker* to the methods [createNewStickerSet](/bots/api/methods/createnewstickerset.md) and [addStickerToSet](/bots/api/methods/addstickertoset.md).

### 2021

#### December 30, 2021

**Bot API 5.6**

- Improved support for [Protected Content](https://telegram.org/blog/protected-content-delete-by-date-and-more#protected-content-in-groups-and-channels).
- Added the parameter *protect_content* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendPoll](/bots/api/methods/sendpoll.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [sendGame](/bots/api/methods/sendgame.md), [sendMediaGroup](/bots/api/methods/sendmediagroup.md), [copyMessage](/bots/api/methods/copymessage.md), [forwardMessage](/bots/api/methods/forwardmessage.md) to allow sending messages with protected content to any chat.
- Added support for [spoiler entities](https://telegram.org/blog/reactions-spoilers-translations#spoilers), which will work in Telegram versions released after December 30, 2021. Older clients will display *unsupported message*.
- Added new [MessageEntity](/bots/api/types/messageentity.md) type "spoiler".
- Added the ability to specify spoiler entities using [HTML](/bots/api/formatting.md#html-style) and [MarkdownV2](/bots/api/formatting.md#markdownv2-style) formatting options.

#### December 7, 2021

**Bot API 5.5**

- Bots are now allowed to contact users who sent a join request to a chat where the bot is an administrator with the *can_invite_users* administrator right - even if the user never interacted with the bot before.
- Added support for mentioning users by their ID in inline keyboards. This will only work in Telegram versions released after December 7, 2021. Older clients will display *unsupported message*.
- Added the methods [banChatSenderChat](/bots/api/methods/banchatsenderchat.md) and [unbanChatSenderChat](/bots/api/methods/unbanchatsenderchat.md) for banning and unbanning channel chats in supergroups and channels.
- Added the field *has_private_forwards* to the class [Chat](/bots/api/types/chat.md) for private chats, which can be used to check the possibility of mentioning the user by their ID.
- Added the field *has_protected_content* to the classes [Chat](/bots/api/types/chat.md) and [Message](/bots/api/types/message.md).
- Added the field *is_automatic_forward* to the class [Message](/bots/api/types/message.md).

**Note:** After this update it will become impossible to forward messages from some chats. Use the fields *has_protected_content* in the classes [Message](/bots/api/types/message.md) and [Chat](/bots/api/types/chat.md) to check this.

**Note:** After this update users are able to send messages on behalf of channels they own. Bots are expected to use the field *sender_chat* in the class [Message](/bots/api/types/message.md) to correctly support such messages.

**Note:** As previously announced, user identifiers can now have up to 52 significant bits and require a 64-bit integer or double-precision float type to be stored safely.

#### November 5, 2021

**Bot API 5.4**

- Added the the parameter `creates_join_request` to the methods [createChatInviteLink](/bots/api/methods/createchatinvitelink.md) and [editChatInviteLink](/bots/api/methods/editchatinvitelink.md) for managing chat invite links that create join requests (read more about this on our [blog](https://telegram.org/blog/shared-media-scrolling-calendar-join-requests-and-more#join-requests-for-groups-and-channels)).
- Added the fields `creates_join_request` and `pending_join_request_count` to the class [ChatInviteLink](/bots/api/types/chatinvitelink.md).
- Added the field `name` to the class [ChatInviteLink](/bots/api/types/chatinvitelink.md) and the parameters `name` to the methods [createChatInviteLink](/bots/api/methods/createchatinvitelink.md) and [editChatInviteLink](/bots/api/methods/editchatinvitelink.md) for managing [invite link names](https://telegram.org/blog/shared-media-scrolling-calendar-join-requests-and-more#unique-names-for-invite-links).
- Added updates about new requests to join the chat, represented by the class [ChatJoinRequest](/bots/api/types/chatjoinrequest.md) and the field *chat_join_request* in the [Update](/bots/api/types/update.md) class. The bot must be an administrator in the chat with the *can_invite_users* administrator right to receive these updates.
- Added the methods [approveChatJoinRequest](/bots/api/methods/approvechatjoinrequest.md) and [declineChatJoinRequest](/bots/api/methods/declinechatjoinrequest.md) for managing requests to join the chat.
- Added support for the *choose_sticker* action in the method [sendChatAction](/bots/api/methods/sendchataction.md).

-----

>**⚠️ WARNING! ⚠️**
User identifiers will become bigger than `2^31 - 1` before the end of this year and it will be no longer possible to store them in a signed 32-bit integer type. User identifiers will have up to 52 significant bits, so a 64-bit integer or double-precision float type would still be safe for storing them. Please make sure that your code can correctly handle such user identifiers.

-----

#### June 25, 2021

**Bot API 5.3**

**Personalized Commands**

- Bots can now show lists of commands tailored to specific situations - including localized commands for users with different languages, as well as different commands based on chat type or for specific chats, and special lists of commands for chat admins.
- Added the class [BotCommandScope](/bots/api/types/botcommandscope.md), describing the scope to which bot commands apply.
- Added the parameters `scope` and `language_code` to the method [setMyCommands](/bots/api/methods/setmycommands.md) to allow bots specify different commands for different chats and users.
- Added the parameters `scope` and `language_code` to the method [getMyCommands](/bots/api/methods/getmycommands.md).
- Added the method [deleteMyCommands](/bots/api/methods/deletemycommands.md) to allow deletion of the bot's commands for the given scope and user language.
- Improved visibility of bot commands in Telegram apps with the new 'Menu' button in chats with bots, read more on the [blog](https://telegram.org/blog/animated-backgrounds#bot-menu).

**Custom Placeholders**

- Added the ability to specify a custom input field placeholder in the classes [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) and [ForceReply](/bots/api/types/forcereply.md).

**And More**

- Improved documentation of the class [ChatMember](/bots/api/types/chatmember.md) by splitting it into 6 subclasses.
- Renamed the method `kickChatMember` to [banChatMember](/bots/api/methods/banchatmember.md). The old method name can still be used.
- Renamed the method `getChatMembersCount` to [getChatMemberCount](/bots/api/methods/getchatmembercount.md). The old method name can still be used.
- Values of the field `file_unique_id` in objects of the type [PhotoSize](/bots/api/types/photosize.md) and of the fields `small_file_unique_id` and `big_file_unique_id` in objects of the type [ChatPhoto](/bots/api/types/chatphoto.md) were changed.

-----

>**⚠️ WARNING! ⚠️**
After one of the upcoming Bot API updates, user identifiers will become bigger than `2^31 - 1` and it will be no longer possible to store them in a signed 32-bit integer type. User identifiers will have up to 52 significant bits, so a 64-bit integer or double-precision float type would still be safe for storing them. Please make sure that your code can correctly handle such user identifiers.

-----

#### April 26, 2021

**Bot API 5.2**

- Support for [Payments 2.0](https://telegram.org/blog/payments-2-0-scheduled-voice-chats), see [this manual](/bots/payments.md) for more details about the **Bot Payments API**.
- Added the type [InputInvoiceMessageContent](/bots/api/types/inputinvoicemessagecontent.md) to support sending invoices as inline query results.
- Allowed sending invoices to group, supergroup and channel chats.
- Added the fields *max_tip_amount* and *suggested_tip_amounts* to the method [sendInvoice](/bots/api/methods/sendinvoice.md) to allow adding optional tips to the payment.
- The parameter *start_parameter* of the method [sendInvoice](/bots/api/methods/sendinvoice.md) became optional. If the parameter isn't specified, the invoice can be paid directly from forwarded messages.
- Added the field *chat_type* to the class [InlineQuery](/bots/api/types/inlinequery.md), containing the type of the chat, from which the inline request was sent.
- Added the type [VoiceChatScheduled](/bots/api.md#voicechatscheduled) and the field *voice_chat_scheduled* to the class [Message](/bots/api/types/message.md).
- Fixed an error in [sendChatAction](/bots/api/methods/sendchataction.md) documentation to correctly mention "record_voice" and "upload_voice" instead of "record_audio" and "upload_audio" for related to voice note actions. Old action names will still work for backward compatibility.

-----

>**⚠️ WARNING! ⚠️**
After the next Bot API update (Bot API 5.3) there will be a one-time change of the value of the field `file_unique_id` in objects of the type [PhotoSize](/bots/api/types/photosize.md) and of the fields `small_file_unique_id` and `big_file_unique_id` in objects of the type [ChatPhoto](/bots/api/types/chatphoto.md).

-----

>**⚠️ WARNING! ⚠️**
Service messages about non-bot users joining the chat will be soon removed from large groups. We recommend using the "chat_member" update as a replacement.

-----

>**⚠️ WARNING! ⚠️**
After one of the upcoming Bot API updates, user identifiers will become bigger than `2^31 - 1` and it will be no longer possible to store them in a signed 32-bit integer type. User identifiers will have up to 52 significant bits, so a 64-bit integer or double-precision float type would still be safe for storing them. Please make sure that your code can correctly handle such user identifiers.

-----

#### March 9, 2021

**Bot API 5.1**

**Added two new update types**

- Added updates about member status changes in chats, represented by the class [ChatMemberUpdated](/bots/api/types/chatmemberupdated.md) and the fields *my_chat_member* and *chat_member* in the [Update](/bots/api/types/update.md) class. The bot must be an administrator in the chat to receive *chat_member* updates about other chat members. By default, only *my_chat_member* updates about the bot itself are received.

**Improved Invite Links**

- Added the class [ChatInviteLink](/bots/api/types/chatinvitelink.md), representing an invite link to a chat.
- Added the method [createChatInviteLink](/bots/api/methods/createchatinvitelink.md), which can be used to create new invite links in addition to the primary invite link.
- Added the method [editChatInviteLink](/bots/api/methods/editchatinvitelink.md), which can be used to edit non-primary invite links created by the bot.
- Added the method [revokeChatInviteLink](/bots/api/methods/revokechatinvitelink.md), which can be used to revoke invite links created by the bot.

**Voice Chat Info**

- Added the type [VoiceChatStarted](/bots/api.md#voicechatstarted) and the field *voice_chat_started* to the class [Message](/bots/api/types/message.md).
- Added the type [VoiceChatEnded](/bots/api.md#voicechatended) and the field *voice_chat_ended* to the class [Message](/bots/api/types/message.md).
- Added the type [VoiceChatParticipantsInvited](/bots/api.md#voicechatparticipantsinvited) and the field *voice_chat_participants_invited* to the class [Message](/bots/api/types/message.md).
- Added the new administrator privilege *can_manage_voice_chats* to the class [ChatMember](/bots/api/types/chatmember.md) and parameter *can_manage_voice_chats* to the method [promoteChatMember](/bots/api/methods/promotechatmember.md). For now, bots can use this privilege only for passing to other administrators.

**And More**

- Added the type [MessageAutoDeleteTimerChanged](/bots/api/types/messageautodeletetimerchanged.md) and the field *message_auto_delete_timer_changed* to the class [Message](/bots/api/types/message.md).
- Added the parameter *revoke_messages* to the method [kickChatMember](/bots/api.md#kickchatmember), allowing to delete all messages from a group for the user who is being removed.
- Added the new administrator privilege *can_manage_chat* to the class [ChatMember](/bots/api/types/chatmember.md) and parameter *can_manage_chat* to the method [promoteChatMember](/bots/api/methods/promotechatmember.md). This administrator right is implied by any other administrator privilege.
- Supported the new *bowling* animation for the random [dice](/bots/api/types/dice.md). Choose between different animations (dice, darts, basketball, football, bowling, slot machine) by specifying the *emoji* parameter in the method [sendDice](/bots/api/methods/senddice.md).

-----

>**⚠️ WARNING! ⚠️**
After one of the upcoming Bot API updates, some user identifiers will become bigger than `2^31 - 1` and it will be no longer possible to store them in a signed 32-bit integer type. User identifiers will have up to 52 significant bits, so a 64-bit integer or double-precision float type would still be safe for storing them. Please make sure that your code can correctly handle such user identifiers.

-----

### 2020

#### November 4, 2020

Introducing **Bot API 5.0**

**Run Your Own Bot API Server**

- Bot API source code is now available at [telegram-bot-api](https://github.com/tdlib/telegram-bot-api). You can now run your **own Bot API server** locally, boosting your bots' performance.
- Added the method [logOut](/bots/api/methods/logout.md), which can be used to log out from the cloud Bot API server before launching your bot locally. You **must** log out the bot before running it locally, otherwise there is no guarantee that the bot will receive all updates.
- Added the method [close](/bots/api/methods/close.md), which can be used to close the bot instance before moving it from one local server to another.

**Transfer Bot Ownership**

- You can now use [@BotFather](https://t.me/botfather) to transfer your existing bots to another Telegram account. 

**Webhooks**

- Added the parameter *ip_address* to the method [setWebhook](/bots/api/methods/setwebhook.md), allowing to bypass DNS resolving and use the specified fixed IP address to send webhook requests.
- Added the field *ip_address* to the class [WebhookInfo](/bots/api/types/webhookinfo.md), containing the current IP address used for webhook connections creation.
- Added the ability to drop all pending updates when changing webhook URL using the parameter *drop_pending_updates* in the methods [setWebhook](/bots/api/methods/setwebhook.md) and [deleteWebhook](/bots/api/methods/deletewebhook.md).

**Working with Groups**

- The [getChat](/bots/api/methods/getchat.md) request now returns the user's bio for private chats if available.
- The [getChat](/bots/api/methods/getchat.md) request now returns the identifier of the linked chat for supergroups and channels, i.e. the discussion group identifier for a channel and vice versa.
- The [getChat](/bots/api/methods/getchat.md) request now returns the location to which the supergroup is connected (see [Local Groups](https://telegram.org/blog/contacts-local-groups)). Added the class [ChatLocation](/bots/api/types/chatlocation.md) to represent the location.
- Added the parameter *only_if_banned* to the method [unbanChatMember](/bots/api/methods/unbanchatmember.md) to allow safe unban.

**Working with Files**

- Added the field *file_name* to the classes [Audio](/bots/api/types/audio.md) and [Video](/bots/api/types/video.md), containing the name of the original file.
- Added the ability to disable server-side file content type detection using the parameter *disable_content_type_detection* in the method [sendDocument](/bots/api/methods/senddocument.md) and the class [inputMediaDocument](/bots/api/types/inputmediadocument.md).

**Multiple Pinned Messages**

- Added the ability to **pin messages in private chats**.
- Added the parameter *message_id* to the method [unpinChatMessage](/bots/api/methods/unpinchatmessage.md) to allow unpinning of the specific pinned message.
- Added the method [unpinAllChatMessages](/bots/api/methods/unpinallchatmessages.md), which can be used to unpin all pinned messages in a chat.

**File Albums**

- Added support for sending and receiving audio and document albums in the method [sendMediaGroup](/bots/api/methods/sendmediagroup.md).

**Live Locations**

- Added the field *live_period* to the class [Location](/bots/api/types/location.md), representing a maximum period for which the live location can be updated.
- Added support for live location [heading](https://en.wikipedia.org/wiki/Heading_(navigation&#41;): added the field *heading* to the classes [Location](/bots/api/types/location.md), [InlineQueryResultLocation](/bots/api/types/inlinequeryresultlocation.md), [InputLocationMessageContent](/bots/api/types/inputlocationmessagecontent.md) and the parameter *heading* to the methods [sendLocation](/bots/api/methods/sendlocation.md) and [editMessageLiveLocation](/bots/api/methods/editmessagelivelocation.md).
- Added support for proximity alerts in live locations: added the field *proximity_alert_radius* to the classes [Location](/bots/api/types/location.md), [InlineQueryResultLocation](/bots/api/types/inlinequeryresultlocation.md), [InputLocationMessageContent](/bots/api/types/inputlocationmessagecontent.md) and the parameter *proximity_alert_radius* to the methods [sendLocation](/bots/api/methods/sendlocation.md) and [editMessageLiveLocation](/bots/api/methods/editmessagelivelocation.md).
- Added the type [ProximityAlertTriggered](/bots/api/types/proximityalerttriggered.md) and the field *proximity_alert_triggered* to the class [Message](/bots/api/types/message.md).
- Added possibility to specify the horizontal accuracy of a location. Added the field *horizontal_accuracy* to the classes [Location](/bots/api/types/location.md), [InlineQueryResultLocation](/bots/api/types/inlinequeryresultlocation.md), [InputLocationMessageContent](/bots/api/types/inputlocationmessagecontent.md) and the parameter *horizontal_accuracy* to the methods [sendLocation](/bots/api/methods/sendlocation.md) and [editMessageLiveLocation](/bots/api/methods/editmessagelivelocation.md).

**Anonymous Admins**

- Added the field *sender_chat* to the class [Message](/bots/api/types/message.md), containing the sender of a message which is a chat (group or channel). For backward compatibility in non-channel chats, the field *from* in such messages will contain the user 777000 for messages automatically forwarded to the discussion group and the user 1087968824 ([@GroupAnonymousBot](https://t.me/GroupAnonymousBot)) for messages from anonymous group administrators.
- Added the field *is_anonymous* to the class [chatMember](/bots/api/types/chatmember.md), which can be used to distinguish anonymous chat administrators.
- Added the parameter *is_anonymous* to the method [promoteChatMember](/bots/api/methods/promotechatmember.md), which allows to promote anonymous chat administrators. The bot itself should have the *is_anonymous* right to do this. Despite the fact that bots can have the *is_anonymous* right, they will never appear as anonymous in the chat. Bots can use the right only for passing to other administrators.
- Added the custom title of an anonymous message sender to the class [Message](/bots/api/types/message.md) as *author_signature*.

**And More**

- Added the method [copyMessage](/bots/api/methods/copymessage.md), which sends a copy of any message.
- Maximum poll question length increased to 300.
- Added the ability to manually specify text entities instead of specifying the *parse_mode* in the classes [InputMediaPhoto](/bots/api/types/inputmediaphoto.md), [InputMediaVideo](/bots/api/types/inputmediavideo.md), [InputMediaAnimation](/bots/api/types/inputmediaanimation.md), [InputMediaAudio](/bots/api/types/inputmediaaudio.md), [InputMediaDocument](/bots/api/types/inputmediadocument.md), [InlineQueryResultPhoto](/bots/api/types/inlinequeryresultphoto.md), [InlineQueryResultGif](/bots/api/types/inlinequeryresultgif.md), [InlineQueryResultMpeg4Gif](/bots/api/types/inlinequeryresultmpeg4gif.md), [InlineQueryResultVideo](/bots/api/types/inlinequeryresultvideo.md), [InlineQueryResultAudio](/bots/api/types/inlinequeryresultaudio.md), [InlineQueryResultVoice](/bots/api/types/inlinequeryresultvoice.md), [InlineQueryResultDocument](/bots/api/types/inlinequeryresultdocument.md), [InlineQueryResultCachedPhoto](/bots/api/types/inlinequeryresultcachedphoto.md), [InlineQueryResultCachedGif](/bots/api/types/inlinequeryresultcachedgif.md), [InlineQueryResultCachedMpeg4Gif](/bots/api/types/inlinequeryresultcachedmpeg4gif.md), [InlineQueryResultCachedVideo](/bots/api/types/inlinequeryresultcachedvideo.md), [InlineQueryResultCachedAudio](/bots/api/types/inlinequeryresultcachedaudio.md), [InlineQueryResultCachedVoice](/bots/api/types/inlinequeryresultcachedvoice.md), [InlineQueryResultCachedDocument](/bots/api/types/inlinequeryresultcacheddocument.md), [InputTextMessageContent](/bots/api/types/inputtextmessagecontent.md) and the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendPoll](/bots/api/methods/sendpoll.md), [editMessageText](/bots/api/methods/editmessagetext.md), [editMessageCaption](/bots/api/methods/editmessagecaption.md).
- Added the fields *google_place_id* and *google_place_type* to the classes [Venue](/bots/api/types/venue.md), [InlineQueryResultVenue](/bots/api/types/inlinequeryresultvenue.md), [InputVenueMessageContent](/bots/api/types/inputvenuemessagecontent.md) and the optional parameters *google_place_id* and *google_place_type* to the method [sendVenue](/bots/api/methods/sendvenue.md) to support Google Places as a venue API provider.
- Added the field *allow_sending_without_reply* to the methods [sendMessage](/bots/api/methods/sendmessage.md), [sendPhoto](/bots/api/methods/sendphoto.md), [sendVideo](/bots/api/methods/sendvideo.md), [sendAnimation](/bots/api/methods/sendanimation.md), [sendAudio](/bots/api/methods/sendaudio.md), [sendDocument](/bots/api/methods/senddocument.md), [sendSticker](/bots/api/methods/sendsticker.md), [sendVideoNote](/bots/api/methods/sendvideonote.md), [sendVoice](/bots/api/methods/sendvoice.md), [sendLocation](/bots/api/methods/sendlocation.md), [sendVenue](/bots/api/methods/sendvenue.md), [sendContact](/bots/api/methods/sendcontact.md), [sendPoll](/bots/api/methods/sendpoll.md), [sendDice](/bots/api/methods/senddice.md), [sendInvoice](/bots/api/methods/sendinvoice.md), [sendGame](/bots/api/methods/sendgame.md), [sendMediaGroup](/bots/api/methods/sendmediagroup.md) to allow sending messages not a as reply if the replied-to message has already been deleted.

**And Last but not Least**

- Supported the new **football** and **slot machine** animations for the random [dice](/bots/api/types/dice.md). Choose between different animations (dice, darts, basketball, football, slot machine) by specifying the *emoji* parameter in the method [sendDice](/bots/api/methods/senddice.md).

#### June 4, 2020

**Bot API 4.9**

- Added the new field *via_bot* to the [Message](/bots/api/types/message.md) object. You can now know which bot was used to send a message.
- Supported video thumbnails for inline [GIF](/bots/api/types/inlinequeryresultgif.md) and [MPEG4](/bots/api/types/inlinequeryresultmpeg4gif.md) animations.
- Supported the new basketball animation for the random [dice](/bots/api/types/dice.md). Choose between different animations (dice, darts, basketball) by specifying the *emoji* parameter in the method [sendDice](/bots/api/methods/senddice.md).

#### April 24, 2020

**Bot API 4.8**

- Supported explanations for [Quizzes 2.0](https://telegram.org/blog/400-million#better-quizzes). Add explanations by specifying the parameters *explanation* and *explanation_parse_mode* in the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the fields *explanation* and *explanation_entities* to the [Poll](/bots/api/types/poll.md) object.
- Supported timed polls that automatically close at a certain date and time. Set up by specifying the parameter *open_period* or *close_date* in the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the fields *open_period* and *close_date* to the [Poll](/bots/api/types/poll.md) object.
- Supported the new [darts](https://telegram.org/blog/400-million#bullseye) animation for the dice mini-game. Choose between the default dice animation and darts animation by specifying the parameter *emoji* in the method [sendDice](/bots/api/methods/senddice.md).
- Added the field *emoji* to the [Dice](/bots/api/types/dice.md) object.

#### March 30, 2020

**Bot API 4.7**

- Added the method [sendDice](/bots/api/methods/senddice.md) for sending a dice message, which will have a random value from 1 to 6. (Yes, we're aware of the *"proper"* singular of *die*. But it's awkward, and we decided to help it change. One dice at a time!)
- Added the field [dice](/bots/api/types/dice.md) to the [Message](/bots/api/types/message.md) object.
- Added the method [getMyCommands](/bots/api/methods/getmycommands.md) for getting the current list of the bot's commands.
- Added the method [setMyCommands](/bots/api/methods/setmycommands.md) for changing the list of the bot's commands through the Bot API instead of [@BotFather](https://t.me/botfather).
- Added the ability to create animated sticker sets by specifying the parameter *tgs_sticker* instead of *png_sticker* in the method [createNewStickerSet](/bots/api/methods/createnewstickerset.md).
- Added the ability to add animated stickers to sets created by the bot by specifying the parameter *tgs_sticker* instead of *png_sticker* in the method [addStickerToSet](/bots/api/methods/addstickertoset.md).
- Added the field *thumb* to the [StickerSet](/bots/api/types/stickerset.md) object.
- Added the ability to change thumbnails of sticker sets created by the bot using the method [setStickerSetThumb](/bots/api.md#setstickersetthumb).

#### January 23, 2020

**Bot API 4.6**

- Supported [Polls 2.0](https://telegram.org/blog/polls-2-0-vmq).
- Added the ability to send non-anonymous, multiple answer, and quiz-style polls: added the parameters *is_anonymous*, *type*, *allows_multiple_answers*, *correct_option_id*, *is_closed* options to the method [sendPoll](/bots/api/methods/sendpoll.md).
- Added the object [KeyboardButtonPollType](/bots/api/types/keyboardbuttonpolltype.md) and the field *request_poll* to the object [KeyboardButton](/bots/api/types/keyboardbutton.md).
- Added updates about changes of user answers in non-anonymous polls, represented by the object [PollAnswer](/bots/api/types/pollanswer.md) and the field *poll_answer* in the [Update](/bots/api/types/update.md) object. 
- Added the fields *total_voter_count*, *is_anonymous*, *type*, *allows_multiple_answers*, *correct_option_id* to the [Poll](/bots/api/types/poll.md) object.
- Bots can now send polls to private chats.
- Added more information about the bot in response to the [getMe](/bots/api/methods/getme.md) request: added the fields *can_join_groups*, *can_read_all_group_messages* and *supports_inline_queries* to the [User](/bots/api/types/user.md) object.
- Added the optional field *language* to the [MessageEntity](/bots/api/types/messageentity.md) object.

### 2019

#### December 31, 2019

**Bot API 4.5**

- Added support for two new [MessageEntity](/bots/api/types/messageentity.md) types, *underline* and *strikethrough*.
- Added support for nested [MessageEntity](/bots/api/types/messageentity.md) objects. Entities can now contain other entities. If two entities have common characters then one of them is fully contained inside the other.
- Added support for nested entities and the new tags `<u>/<ins>` (for underlined text) and `<s>/<strike>/<del>` (for strikethrough text) in parse mode HTML.
- Added a new parse mode, [MarkdownV2](/bots/api/formatting.md#markdownv2-style), which supports nested entities and two new entities `__` (for underlined text) and `~` (for strikethrough text). Parse mode [Markdown](/bots/api/formatting.md#markdown-style) remains unchanged for backward compatibility.
- Added the field *file_unique_id* to the objects [Animation](/bots/api/types/animation.md), [Audio](/bots/api/types/audio.md), [Document](/bots/api/types/document.md), [PassportFile](/bots/api/types/passportfile.md), [PhotoSize](/bots/api/types/photosize.md), [Sticker](/bots/api/types/sticker.md), [Video](/bots/api/types/video.md), [VideoNote](/bots/api/types/videonote.md), [Voice](/bots/api/types/voice.md), [File](/bots/api/types/file.md) and the fields *small_file_unique_id* and *big_file_unique_id* to the object [ChatPhoto](/bots/api/types/chatphoto.md). The new fields contain a unique file identifier, which is supposed to be the same over time and for different bots, but can't be used to download or reuse the file.
- Added the field *custom_title* to the [ChatMember](/bots/api/types/chatmember.md) object.
- Added the new method [setChatAdministratorCustomTitle](/bots/api/methods/setchatadministratorcustomtitle.md) to manage the custom titles of administrators promoted by the bot.
- Added the field *slow_mode_delay* to the [Chat](/bots/api/types/chat.md) object.

#### July 29, 2019

**Bot API 4.4**

- Added support for [**animated stickers**](https://telegram.org/blog/animated-stickers). New field *is_animated* in [Sticker](/bots/api/types/sticker.md) and [StickerSet](/bots/api/types/stickerset.md) objects, animated stickers can now be used in [sendSticker](/bots/api/methods/sendsticker.md) and [InlineQueryResultCachedSticker](/bots/api/types/inlinequeryresultcachedsticker.md).
- Added support for [**default permissions**](https://telegram.org/blog/permissions-groups-undo) in groups. New object [ChatPermissions](/bots/api/types/chatpermissions.md), containing actions which a member can take in a chat. New field *permissions* in the [Chat](/bots/api/types/chat.md) object; new method [setChatPermissions](/bots/api/methods/setchatpermissions.md).
- The field *all_members_are_administrators* has been removed from the documentation for the [Chat](/bots/api/types/chat.md) object. The field is still returned in the object for backward compatibility, but new bots should use the *permissions* field instead.
- Added support for more permissions for group and supergroup members: added the new field *can_send_polls* to [ChatMember](/bots/api/types/chatmember.md) object, added *can_change_info*, *can_invite_users*, *can_pin_messages* in [ChatMember](/bots/api/types/chatmember.md) object for restricted users (previously available only for administrators).
- The method [restrictChatMember](/bots/api/methods/restrictchatmember.md) now takes the new user permissions in a single argument of the type [ChatPermissions](/bots/api/types/chatpermissions.md). The old way of passing parameters will keep working for a while for backward compatibility.
- Added *description* support for basic groups (previously available in supergroups and channel chats). You can pass a group's chat_id to [setChatDescription](/bots/api/methods/setchatdescription.md) and receive the group's description in the [Chat](/bots/api/types/chat.md) object in the response to [getChat](/bots/api/methods/getchat.md) method.
- Added *invite_link* support for basic groups (previously available in supergroups and channel chats). You can pass a group's chat_id to [exportChatInviteLink](/bots/api/methods/exportchatinvitelink.md) and receive the group's invite link in the [Chat](/bots/api/types/chat.md) object in the response to [getChat](/bots/api/methods/getchat.md) method.
- File identifiers from the [ChatPhoto](/bots/api/types/chatphoto.md) object are now invalidated and can no longer be used whenever the photo is changed.
- All **webhook requests** from the Bot API are now coming from the subnets `149.154.160.0/20` and `91.108.4.0/22`. Most users won't need to do anything to continue receiving webhooks. If you control inbound access with a firewall, you may need to update your configuration. You can always find the list of actual IP addresses of servers used to send webhooks there: [https://core.telegram.org/bots/webhooks](/bots/webhooks.md).
- As of the **next Bot API** update (**version 4.5**), nested [MessageEntity](/bots/api/types/messageentity.md) objects will be allowed in message texts and captions. Please make sure that your code can correctly handle such entities.

#### May 31, 2019

**Bot API 4.3**

- Added support for [**Seamless Telegram Login**](https://telegram.org/blog/privacy-discussions-web-bots#meet-seamless-web-bots) on external websites.
- Added the new object [LoginUrl](/bots/api/types/loginurl.md) and the new field *login_url* to the [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md) object which allows to **automatically authorize** users before they go to a URL specified by the bot. Users will be asked to confirm authorization in their Telegram app (needs version 5.7 or higher) when they press the button:

<div class="blog_image_wrap">
  <a href="/file/811140015/1734/8VZFkwWXalM.97872/6127fa62d8a0bf2b3c" target="_blank"><img src="/file/811140909/1631/20k1Z53eiyY.23995/c541e89b74253623d9" title="TITLE" alt="TITLE" srcset="/file/811140015/1734/8VZFkwWXalM.97872/6127fa62d8a0bf2b3c , 2x" /></a>
</div>

**Also in this update:**

- Added the field `reply_markup` to the [Message](/bots/api/types/message.md) object, containing the inline keyboard attached to the message.
- If a message with an inline keyboard is forwarded, the forwarded message will now have an inline keyboard if the keyboard contained only *url* and *login_url* buttons or if the message was sent via a bot and the keyboard contained only *url*, *login_url*, *switch_inline_query* or *switch_inline_query_current_chat* buttons. In the latter case, *switch_inline_query_current_chat* buttons are replaced with *switch_inline_query* buttons.
- Bots now receive the *edited_message* [Update](/bots/api/types/update.md) even if only *Message.reply_markup* has changed.
- Bots that have the *can_edit_messages* right in a channel can now use the method [editMessageReplyMarkup](/bots/api/methods/editmessagereplymarkup.md) for messages written by other administrators forever without the 48 hours limit.
- Don't forget that starting in **July 2019**, **webhook requests** from Bot API will be coming from the subnets `149.154.160.0/20` and `91.108.4.0/22`. Most users won't need to do anything to continue receiving webhooks. If you control inbound access with a firewall, you may need to update your configuration. You can always find the list of actual IP addresses of servers used to send webhooks there: [https://core.telegram.org/bots/webhooks](/bots/webhooks.md).

#### April 14, 2019

**Bot API 4.2**

- Added support for native polls: added the object [Poll](/bots/api/types/poll.md), the methods [sendPoll](/bots/api/methods/sendpoll.md) and [stopPoll](/bots/api/methods/stoppoll.md) and the field *poll* in the [Message](/bots/api/types/message.md) and [Update](/bots/api/types/update.md) objects.
- The method [deleteMessage](/bots/api/methods/deletemessage.md) can now be used to delete messages sent by a user to the bot in private chats within 48 hours.
- Added support for pinned messages in basic groups in addition to supergroups and channel chats: you can pass group's chat_id to [pinChatMessage](/bots/api/methods/pinchatmessage.md) and [unpinChatMessage](/bots/api/methods/unpinchatmessage.md), and receive the pinned group message in [Chat](/bots/api/types/chat.md) object.
- Added the field *is_member* to the [ChatMember](/bots/api/types/chatmember.md) object, which can be used to find whether a restricted user is a member of the chat.
- Added the field *forward_sender_name* to the [Message](/bots/api/types/message.md) object, containing name of the sender who has opted to hide their account.
- Starting in July 2019, webhook requests from Bot API will be coming from the subnets `149.154.160.0/20` and `91.108.4.0/22`. Most users won't need to do anything to continue receiving webhooks. If you control inbound access with a firewall, you may need to update your configuration. You can always find the list of actual IP addresses of servers used to send webhooks there: [https://core.telegram.org/bots/webhooks](/bots/webhooks.md).
- Document thumbnails now should be inscribed in a 320x320 square instead of 90x90.

### 2018

#### August 27, 2018

**Bot API 4.1**

- Added support for translated versions of documents in [Telegram Passport](/passport.md).
- New field *translation* in [EncryptedPassportElement](/bots/api/types/encryptedpassportelement.md).
- New errors: [PassportElementErrorTranslationFile](/bots/api/types/passportelementerrortranslationfile.md) and [PassportElementErrorTranslationFiles](/bots/api/types/passportelementerrortranslationfile.md) and [PassportElementErrorUnspecified](/bots/api/types/passportelementerrorunspecified.md).

#### July 26, 2018

**Bot API 4.0**.

- Added support for [**Telegram Passport**](https://telegram.org/blog/passport). See the official announcement on the [blog](https://telegram.org/blog) and the [manual](/passport.md) for details.
- Added support for **editing the media content of messages**: added the method [editMessageMedia](/bots/api/methods/editmessagemedia.md) and new types [InputMediaAnimation](/bots/api/types/inputmediaanimation.md), [InputMediaAudio](/bots/api/types/inputmediaaudio.md), and [InputMediaDocument](/bots/api/types/inputmediadocument.md).
- Added the field *thumb* to the [Audio](/bots/api/types/audio.md) object to contain the thumbnail of the album cover to which the music file belongs.
- Added support for attaching custom thumbnails to uploaded files. For animations, audios, videos and video notes, which are less than 10 MB in size, thumbnails are generated automatically.
- `tg://` URLs now can be used in inline keyboard url buttons and `text_link` message entities. 
- Added the method [sendAnimation](/bots/api/methods/sendanimation.md), which can be used instead of [sendDocument](/bots/api/methods/senddocument.md) to send animations, specifying their duration, width and height.
- Added the field [animation](/bots/api/types/animation.md) to the [Message](/bots/api/types/message.md) object. For backward compatibility, when this field is set, the *document* field will be also set.
- Added two new [MessageEntity](/bots/api/types/messageentity.md) types: *cashtag* and *phone_number*.
- Added support for Foursquare venues: added the new field *foursquare_type* to the objects [Venue](/bots/api/types/venue.md), [InlineQueryResultVenue](/bots/api/types/inlinequeryresultvenue.md) and [InputVenueMessageContent](/bots/api/types/inputvenuemessagecontent.md), and the parameter *foursquare_type* to the [sendVenue](/bots/api/methods/sendvenue.md) method.
- You can now create inline mentions of users, who have pressed your bot's callback buttons.
- You can now use the `Retry-After` response header to configure the delay after which the Bot API will retry the request after an unsuccessful response from a webhook.
- If a webhook returns the HTTP error `410 Gone` for all requests for more than 23 hours successively, it can be automatically removed.
- Added [vCard](https://en.wikipedia.org/wiki/VCard) support when sharing contacts: added the field *vcard* to the objects [Contact](/bots/api/types/contact.md), [InlineQueryResultContact](/bots/api/types/inlinequeryresultcontact.md), [InputContactMessageContent](/bots/api/types/inputcontactmessagecontent.md) and the method [sendContact](/bots/api/methods/sendcontact.md).

#### February 13, 2018

**Bot API 3.6**.

- Supported [text formatting](/bots/api/formatting.md) in media captions. Specify the desired *parse_mode* ([Markdown](/bots/api/formatting.md#markdown-style) or [HTML](/bots/api/formatting.md#html-style)) when you provide a caption.
- In supergroups, if the bot receives a message that is a reply, it will also receive the message to which that message is replying - even if the original message is inaccessible due to the bot's privacy settings. (In other words, replying to any message in a supergroup with a message that mentions the bot or features a command for it acts as forwarding the original message to the bot). 
- Added the new field *connected_website* to [Message](/bots/api/types/message.md). The bot will receive a message with this field in a private chat when a user logs in on the bot's connected website using the [Login Widget](/widgets/login.md) and allows sending messages from your bot.
- Added the new parameter *supports_streaming* to the [sendVideo](/bots/api/methods/sendvideo.md) method and a field with the same name to the [InputMediaVideo](/bots/api/types/inputmediavideo.md) object.

### 2017

#### November 17, 2017

**Bot API 3.5**.

- Added the new method [sendMediaGroup](/bots/api/methods/sendmediagroup.md) and two kinds of [InputMedia](/bots/api/types/inputmedia.md) objects to support the new [albums feature](https://telegram.org/blog/albums-saved-messages).
- Added support for pinning messages in channels. [pinChatMessage](/bots/api/methods/pinchatmessage.md) and [unpinChatMessage](/bots/api/methods/unpinchatmessage.md) accept channels.
- Added the new fields *provider_data*, *send_phone_number_to_provider*, *send_email_to_provider* to [sendInvoice](/bots/api/methods/sendinvoice.md) for sharing information about the invoice with the payment provider.

#### October 11, 2017

**Bot API 3.4**.

- Bots can now send and receive [Live Locations](https://telegram.org/blog/live-locations). Added new field *live_period* to the [sendLocation](/bots/api/methods/sendlocation.md) method and the [editMessageLiveLocation](/bots/api/methods/editmessagelivelocation.md) and [stopMessageLiveLocation](/bots/api/methods/stopmessagelivelocation.md) methods as well as the necessary objects for inline bots.
- Bots can use the new [setChatStickerSet](/bots/api/methods/setchatstickerset.md) and [deleteChatStickerSet](/bots/api/methods/deletechatstickerset.md) methods to manage [group sticker sets](https://telegram.org/blog#stickers-of-the-group).
- The [getChat](/bots/api/methods/getchat.md) request now returns the group's sticker set for supergroups if available.
- Bots now receive entities from media captions in the new field *caption_entities* in [Message](/bots/api/types/message.md).

#### August 23, 2017

**Bot API 3.3**.

- Bots can now mention users via [inline mentions](/bots/api/formatting.md), without using usernames.
- [getChat](/bots/api/methods/getchat.md) now also returns pinned messages in supergroups, if present. Added the new field *pinned_message* to the [Chat](/bots/api/types/chat.md) object.
- Added the new fields *author_signature* and *forward_signature* to the [Message](/bots/api/types/message.md) object.
- Added the new field *is_bot* to the [User](/bots/api/types/user.md) object.

#### July 21, 2017

**Bot API 3.2**. Teach your bot to handle [stickers and sticker sets](/bots/api.md#stickers).

- Added new methods for working with stickers: [getStickerSet](/bots/api/methods/getstickerset.md), [uploadStickerFile](/bots/api/methods/uploadstickerfile.md), [createNewStickerSet](/bots/api/methods/createnewstickerset.md), [addStickerToSet](/bots/api/methods/addstickertoset.md), [setStickerPositionInSet](/bots/api/methods/setstickerpositioninset.md), and [deleteStickerFromSet](/bots/api/methods/deletestickerfromset.md).
- Added the fields *set_name* and *mask_position* to the [Sticker](/bots/api/types/sticker.md) object, plus two new objects, [StickerSet](/bots/api/types/stickerset.md), and [MaskPosition](/bots/api/types/maskposition.md).

#### June 30, 2017

**Bot API 3.1**. Build your own robotic police force for supergoups with these new methods for admin bots:

- Added new methods [restrictChatMember](/bots/api/methods/restrictchatmember.md) and [promoteChatMember](/bots/api/methods/promotechatmember.md) to manage users and admins, added new parameter *until_date* to [kickChatMember](/bots/api.md#kickchatmember) for temporary bans.
- Added new methods [exportChatInviteLink](/bots/api/methods/exportchatinvitelink.md), [setChatPhoto](/bots/api/methods/setchatphoto.md), [deleteChatPhoto](/bots/api/methods/deletechatphoto.md), [setChatTitle](/bots/api/methods/setchattitle.md), [setChatDescription](/bots/api/methods/setchatdescription.md), [pinChatMessage](/bots/api/methods/pinchatmessage.md) and [unpinChatMessage](/bots/api/methods/unpinchatmessage.md) to manage groups and channels.
- Added the new fields *photo*, *description* and *invite_link* to the [Chat](/bots/api/types/chat.md) object.
- Added the new fields *until_date*, *can_be_edited*, *can_change_info*, *can_post_messages*, *can_edit_messages*, *can_delete_messages*, *can_invite_users*, *can_restrict_members*, *can_pin_messages*, *can_promote_members*, *can_send_messages*, *can_send_media_messages*, *can_send_other_messages* and *can_add_web_page_previews* to the [ChatMember](/bots/api/types/chatmember.md) object.

#### May 18, 2017

Introducing **Bot API 3.0**.

**NEW Payment Platform**

See [Introduction to Bot Payments](/bots/payments.md) for a brief overview. If you're not a developer, you may like [this user-friendly blog post](https://telegram.org/blog/payments) better.

- Your bot can now accept [payments](/bots/api.md#payments) for goods and services via Telegram. 
- Added new kinds of [updates](/bots/api/types/update.md), *shipping_query* and *pre_checkout_query*, and new types of [message](/bots/api/types/message.md) content, *invoice* and *successful_payment*.
- Added new methods for payments: [sendInvoice](/bots/api/methods/sendinvoice.md), [answerShippingQuery](/bots/api/methods/answershippingquery.md), and [answerPreCheckoutQuery](/bots/api/methods/answerprecheckoutquery.md).
- Added a new type of button, the **pay** button to [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md).

**NEW Video Messages**

- As of Telegram v.4.0, users can send short rounded [video messages](https://telegram.org/blog/payments), using an interface similar to that of voice notes.
- Added the [sendVideoNote](/bots/api/methods/sendvideonote.md) method, the new field *video_note* to [Message](/bots/api/types/message.md), the fields *record_video_note* or *upload_video_note* to [sendChatAction](/bots/api/methods/sendchataction.md).

**NEW Multilingual Bots**

- The [User](/bots/api/types/user.md) object now may have a *language_code* field that contains the [IETF language tag](https://en.wikipedia.org/wiki/IETF_language_tag) of the user's language.
- Thanks to this, your bot can now offer localized responses to users that speak different languages.

**More power to admin bots**

- [unbanChatMemeber](/bots/api/methods/unbanchatmember.md) now also works in channels!
- New method [deleteMessage](/bots/api/methods/deletemessages.md) that allows the bot to delete its own messages, as well as messages posted by other in groups and channels where the bot is an administrator.

**Minor Changes**

- Replaced the field *new_chat_member* in [Message](/bots/api/types/message.md) with *new_chat_members* (the old field will still be available for a while for compatibility purposes).
- [Inline keyboards](/bots/api/types/inlinekeyboardbutton.md) with *switch_inline_query* and *switch_inline_query_current_chat* can no longer be sent to channels because they are useless there.
- New fields *gif_duration* in [InlineQueryResultGif](/bots/api/types/inlinequeryresultgif.md) and *mpeg4_duration* in [InlineQueryResultMpeg4Gif](/bots/api/types/inlinequeryresultmpeg4gif.md).

### 2016

#### December 4, 2016

Introducing **Bot API 2.3.1**, a nifty little update that will give you more control over how your bot gets its updates.

- Use the new field *max_connections* in [setWebhook](/bots/api/methods/setwebhook.md) to optimize your bot's server load
- Use *allowed_updates* in [setWebhook](/bots/api/methods/setwebhook.md) and [getUpdates](/bots/api/methods/getupdates.md) to selectively subscribe to updates of a certain type. Among other things, this allows you to stop getting updates about new posts in channels where your bot is an admin.
- [deleteWebhook](/bots/api/methods/deletewebhook.md) moved out of [setWebhook](/bots/api/methods/setwebhook.md) to get a whole separate method for itself.

#### November 21, 2016

**Bot API 2.3**

- Modified [**bot privacy mode**](/bots/faq.md#what-messages-will-my-bot-get) for the sake of consistency. 
- Your bot can now get **updates about posts in channels**. Added new fields *channel_post* and *edited_channel_post* to [Update](/bots/#update).

- You can now update high scores to a lower value by using the new *force* parameter in [setGameScore](/bots/#setgamescore). Handy for punishing **cheaters** or fixing errors in your game's High Score table.
- Starting today, messages with high scores will be updated with new high scores by default. Use *disable_edit_message* in [setGameScore](/bots/#setgamescore) if you don't want this.
- The *edit_message* parameter from [setGameScore](/bots/#setgamescore) is no longer in use. For backward compatibility, it will be taken into account for a while, unless *disable_edit_message* is passed explicitly.
- Added the new field *forward_from_message_id* to [Message](/bots/#message).
- Added the new parameter *cache_time* to [answerCallbackQuery](/bots/#answercallbackquery). Will eventually work in Telegram apps - somewhere after version 3.14, maybe 3.15.
- Renamed *hide_keyboard* to *remove_keyboard* in [ReplyKeyboardRemove](/bots/#replykeyboardremove) for clarity. *hide_keyboard* will still work for a while for backward compatibility.

#### October 3, 2016

**Bot API 2.2.** [Introducing a new Gaming Platform!](/bots/games.md) See [this introduction](/bots/games.md) for a brief overview.
If you're not a developer, you may like [**this user-friendly blog post**](https://telegram.org/blog/games) better.

* New tools for building [**HTML5 games**](/bots/api.md#games).
* New method [sendGame](/bots/api/methods/sendgame.md), new object [InlineQueryResultGame](/bots/api/types/inlinequeryresultgame.md), new field *game* in [Message](/bots/api/types/message.md).
* New parameter *url* in [answerCallbackQuery](/bots/api/methods/answercallbackquery.md). Create a game and accept the conditions using Botfather to send custom urls that open your games for the user.
* New field *callback_game* in [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md), new fields *game_short_name* and *chat_instance* in [CallbackQuery](/bots/api/types/callbackquery.md), new object [CallbackGame](/bots/api/types/callbackgame.md). 
* New methods [setGameScore](/bots/api/methods/setgamescore.md) and [getGameHighScores](/bots/api/methods/getgamehighscores.md).

**Other changes**

* Making life easier for webhook users. Added a detailed [**Guide to All Things Webhook**](/bots/webhooks.md) that describes every pothole you can run into on the webhook road.
* New method [getWebhookInfo](/bots/api/methods/getwebhookinfo.md) to check current webhook status.

* Added the option to specify an **HTTP URL** for a file in all methods where [InputFile](/bots/api/types/inputfile.md) or *file_id* can be used (except voice messages). Telegram will get the file from the specified URL and send it to the user. Files must be smaller than 5 MB for photos and smaller than 20 MB for all other types of content.
* Use the new *url* parameter in [answerCallbackQuery](/bots/api/methods/answercallbackquery.md) to create buttons that open your bot with user-specific parameters.
* Added new field *switch_inline_query_current_chat* in [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md).
* Added *caption* fields to [sendAudio](/bots/api/methods/sendaudio.md), [sendVoice](/bots/api/methods/sendvoice.md), [InlineQueryResultAudio](/bots/api/types/inlinequeryresultaudio.md), [InlineQueryResultVoice](/bots/api/types/inlinequeryresultvoice.md), [InlineQueryResultCachedAudio](/bots/api/types/inlinequeryresultcachedaudio.md), and [InlineQueryResultCachedVoice](/bots/api/types/inlinequeryresultcachedvoice.md).
- New field *all_members_are_administrators* in the [Chat](/bots/api/types/chat.md) object.
- Certain server responses may now contain the new [*parameters*](/bots/api/types/responseparameters.md) field with expanded info on errors that occurred while processing your requests.

#### May 25, 2016

- [Inline keyboards](/bots/api/types/inlinekeyboardmarkup.md) may now be used in group chats. Channels coming soon.
- Check out [@vote](https://telegram.me/vote) and [@like](https://telegram.me/like) for examples.

#### May 22, 2016

- **Bot API 2.1.** Added more tools for group administrator bots. Your bot can now get a list of administrators and members count in a group, check a user's current status (administrator, creator, left the group, kicked from the group), and leave a group.
- Added new methods: [getChat](/bots/api/methods/getchat.md), [leaveChat](/bots/api/methods/leavechat.md), [getChatAdministrators](/bots/api/methods/getchatadministrators.md), [getChatMember](/bots/api/methods/getchatmember.md), [getChatMembersCount](/bots/api.md#getchatmemberscount).
- Added support for [edited messages](https://telegram.org/blog/edit) and [new mentions](https://telegram.org/blog/edit#new-mentions) from Telegram v.3.9. New fields: *edited_message* in [Update](/bots/api/types/update.md), *edit_date* in [Message](/bots/api/types/message.md), *user* in [MessageEntity](/bots/api/types/messageentity.md). New value *text_mention* for the *type* field in [MessageEntity](/bots/api/types/messageentity.md).

#### May 12, 2016

- Added consistency to what messages bots get in groups and supergroups. [See updated FAQ for details »](/bots/faq.md#what-messages-will-my-bot-get)

#### May 6, 2016

- Added the field *emoji* to the [Sticker](/bots/api/types/sticker.md) object. Your bot can now know the emoji a sticker corresponds to.
- Added the field *forward_from_chat* to the [Message](/bots/api/types/message.md) object for messages forwarded from channels.

#### April 9, 2016

Introducing **Bot API 2.0**. Check out [this page](/bots/2-0-intro.md) for a review of this major update.

- New [**inline keyboards**](/bots/2-0-intro.md#new-inline-keyboards) with **callback** and **URL buttons**. Added new objects [InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md), [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md) and [CallbackQuery](/bots/api/types/callbackquery.md), added *reply_markup* fields to all [InlineQueryResult](/bots/api/types/inlinequeryresult.md) objects. Added field *callback_query* to the [Update](/bots/api/types/update.md) object, new method [answerCallbackQuery](/bots/api/methods/answercallbackquery.md).
- Bots can now [**edit** their messages](/bots/api.md#updating-messages). Added methods [editMessageText](/bots/api/methods/editmessagetext.md), [editMessageCaption](/bots/api/methods/editmessagecaption.md), [editMessageReplyMarkup](/bots/api/methods/editmessagereplymarkup.md).
- Bots can request **location** and **phone number** from the user. The *keyboard* field in the object [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) now supports [KeyboardButton](/bots/api/types/keyboardbutton.md), a new object that can have the fields *request_location* and *request_contact*.

**Inline bots**

- Added support for all content types available on Telegram. **19 types** of [InlineQueryResult](/bots/api/types/inlinequeryresult.md) objects are now supported.
- Inline bots can now **substitute** all kinds of content with text. Added 4 types of [InputMessageContent](/bots/api/types/inputmessagecontent.md) objects.
- Your inline bot can also ask users for permission to use their location. Added the new Botfather command `/setinlinegeo`, added field *location* to the [InlineQuery](/bots/api/types/inlinequery.md) object, added fields *location* and *inline_message_id* to the [ChosenInlineResult](/bots/api/types/choseninlineresult.md) object.
- Added an easy way to **switch** between inline mode and a private chat with the bot - useful for settings, establishing external connections and teaching users how to use your bot in inline mode. Added parameters *switch_pm_text* and *switch_pm_parameter* to the method [answerInlineQuery](/bots/api/methods/answerinlinequery.md).

**Miscellaneous**

- Added group **administration** tools. New methods [kickChatMember](/bots/api.md#kickchatmember) and [unbanChatMember](/bots/api/methods/unbanchatmember.md).
- Added fields *venue*, *pinned_message* and *entities* to the [Message](/bots/api/types/message.md) object. Added new objects [MessageEntity](/bots/api/types/messageentity.md) and [Venue](/bots/api/types/venue.md), new methods [sendVenue](/bots/api/methods/sendvenue.md) and [sendContact](/bots/api/methods/sendcontact.md).
- Renamed the fields *new_chat_participant* and *left_chat_participant* of the [Message](/bots/api/types/message.md) object to *new_chat_member* and *left_chat_member*.

#### February 20, 2016

- Added the *disable_notification* parameter to all methods that send messages or any kind.
- Removed backward compatibility from the method [sendAudio](/bots/api/methods/sendaudio.md). Voice messages now must be sent using the method [sendVoice](/bots/api/methods/sendvoice.md). There is no more need to specify a non-empty title or performer while sending the audio by *file_id*.

#### January 20, 2016

- By the way, you can use both HTML-style and markdown-style formatting in your bot's messages to send bold, italic or fixed-width text and inline links. All official Telegram clients support this. See [Formatting options](/bots/api/formatting.md) for details.

#### January 14, 2016

- You can now [collect feedback](/bots/inline.md#collecting-feedback) on which results provided by your inline bot get chosen by the users. Added the `setinlinefeedback` command for Botfather, new type [ChosenInlineResult](/bots/api/types/choseninlineresult.md), new field *chosen_inline_result* to the [Update](/bots/api/types/update.md) object.

#### January 4, 2016

- Added support for [Inline Mode](/bots/inline.md), a new way for people to contact your bot by typing its username and a query in the text input field in any chat. Enable by sending `/setinline` to [@BotFather](https://telegram.me/botfather).
- New optional field *inline_query* added to the [Update](/bots/api/types/update.md) object.
- Added new method [answerInlineQuery](/bots/api/methods/answerinlinequery.md) and new objects [InlineQuery](/bots/api/types/inlinequery.md), [InlineQueryResultArticle](/bots/api/types/inlinequeryresultarticle.md), [InlineQueryResultPhoto](/bots/api/types/inlinequeryresultphoto.md), [InlineQueryResultGif](/bots/api/types/inlinequeryresultgif.md), [InlineQueryResultMpeg4Gif](/bots/api/types/inlinequeryresultmpeg4gif.md) and [InlineQueryResultVideo](/bots/api/types/inlinequeryresultvideo.md).

### 2015

#### November, 2015

- Added support for [supergroups](https://telegram.org/blog/supergroups). The *Type* field in the [Chat](/bots/api/types/chat.md) object can now contain 'supergroup'.
- New optional fields added to the [Message](/bots/api/types/message.md) object: *supergroup_chat_created*, *migrate_to_chat_id*, *migrate_from_chat_id* and *channel_chat_created*.

#### October 8, 2015

- Added initial channel support for bots (no Telegram clients support this at the moment, please wait for updates):
- The *Chat* field in the [Message](/bots/api/types/message.md) is now of the new type [Chat](/bots/api/types/chat.md).
- You can now pass a channel username (in the format `@channelusername`) in the place of *chat_id* in all methods (and instead of *from_chat_id* in [forwardMessage](/bots/api/methods/forwardmessage.md)). For this to work, the bot must be an administrator in the channel (and that's exactly what Telegram clients don't support yet - adding bots as administrators coming soon).

#### September 18, 2015

- Bots can now download files and media sent by users.
- Added [getFile](/bots/api/methods/getfile.md) and [File](/bots/api/types/file.md).

#### September 7, 2015

- You can now [pass parameters](/bots/api.md#making-requests) using *application/json* (please note that this doesn't work for file uploads: use *multipart/form-data* to upload files).
- Added very basic [markdown support](/bots/api.md#using-markdown). New field *parse_mode* added to [sendMessage](/bots/api/methods/sendmessage.md). For the moment messages with markdown will be displayed correctly only in Telegram for **Android**. Other official apps will catch up soon.

#### August 29, 2015

- Added support for self-signed certificates: upload your certificate using the *certificate* parameter in the [setWebhook](/bots/api/methods/setwebhook.md) method.
- You can now make [new requests](/bots/api.md#making-requests-when-getting-updates) when responding to webhook updates.

#### August 15, 2015

- Added new type **[Voice](/bots/api/types/voice.md)** and new method [**sendVoice**](/bots/api/methods/sendvoice.md) for sending voice messages.
- Earlier **[Audio](/bots/api/types/audio.md)** and **[sendAudio](/bots/api/methods/sendaudio.md)** should now be used for sending music files. Telegram clients will show such files in the in-app music player. If you were using [**sendAudio**](/bots/api/methods/sendaudio.md) for your bot to send voice messages, please use [**sendVoice**](/bots/api/methods/sendaudio.md) instead.
- Added optional fields *performer*, *title* to the [**Audio**](/bots/api/types/audio.md) object and [**sendAudio**](/bots/api/methods/sendaudio.md) method.
- Added optional field *voice* to the [**Message**](/bots/api/types/message.md) object.

#### July 2015

- The **thumb** field is now optional for [Video](/bots/api/types/video.md), [Sticker](/bots/api/types/sticker.md) and [Document](/bots/api/types/document.md) objects
- The API now supports both video and photo captions. The **caption** field has been removed from the [Video](/bots/api/types/video.md) object and added to the [Message](/bots/api/types/message.md) object instead. 
- **caption** and **duration** optional fields have been added to the [sendVideo](/bots/api/methods/sendvideo.md) method.
- Fixed typo: **user_id** in the Contact object is now correctly labeled as Integer, not String

#### June 24, 2015

The bot platform is [officially launched](https://telegram.org/blog/bot-revolution).

> **[Back to the Bot API Manual »](/bots/api.md)**

<!-- hew:origin /bots/api/types/acceptedgifttypes.md -->
# AcceptedGiftTypes

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [AcceptedGiftTypes](/bots/api#acceptedgifttypes).

This object describes the types of gifts that can be gifted to a user or a chat.

|Field|Type|Description|
|-----------|
|unlimited_gifts|Boolean|*True*, if unlimited regular gifts are accepted|
|limited_gifts|Boolean|*True*, if limited regular gifts are accepted|
|unique_gifts|Boolean|*True*, if unique gifts or gifts that can be upgraded to unique for free are accepted|
|premium_subscription|Boolean|*True*, if a Telegram Premium subscription is accepted|
|gifts_from_channels|Boolean|*True*, if transfers of unique gifts from channels are accepted|

<!-- hew:origin /bots/api/types/affiliateinfo.md -->
# AffiliateInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [AffiliateInfo](/bots/api#affiliateinfo).

Contains information about the affiliate that received a commission via this transaction.

|Field|Type|Description|
|-----------|
|affiliate_user|[User](/bots/api/types/user.md)|*Optional*. The bot or the user that received an affiliate commission if it was received by a bot or a user|
|affiliate_chat|[Chat](/bots/api/types/chat.md)|*Optional*. The chat that received an affiliate commission if it was received by a chat|
|commission_per_mille|Integer|The number of Telegram Stars received by the affiliate for each 1000 Telegram Stars received by the bot from referred users|
|amount|Integer|Integer amount of Telegram Stars received by the affiliate from the transaction, rounded to 0; can be negative for refunds|
|nanostar_amount|Integer|*Optional*. The number of 1/1000000000 shares of Telegram Stars received by the affiliate; from -999999999 to 999999999; can be negative for refunds|

<!-- hew:origin /bots/api/types/animation.md -->
# Animation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Animation](/bots/api#animation).

This object represents an animation file (GIF or H.264/MPEG-4 AVC video without sound).

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|width|Integer|Video width as defined by the sender|
|height|Integer|Video height as defined by the sender|
|duration|Integer|Duration of the video in seconds as defined by the sender|
|thumbnail|[PhotoSize](/bots/api/types/photosize.md)|*Optional*. Animation thumbnail as defined by the sender|
|file_name|String|*Optional*. Original animation filename as defined by the sender|
|mime_type|String|*Optional*. MIME type of the file as defined by the sender|
|file_size|Integer|*Optional*. File size in bytes. It can be bigger than 2^31 and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this value.|

<!-- hew:origin /bots/api/types/areaposition.md -->
# AreaPosition

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [AreaPosition](/bots/api#areaposition).

Describes the position of a rectangle area on a story media or a TON wallet card.

|Field|Type|Description|
|-----------|
|x_percentage|Float|The abscissa of the area's center, as a percentage of the media or the card width|
|y_percentage|Float|The ordinate of the area's center, as a percentage of the media or the card height|
|width_percentage|Float|The width of the area's rectangle, as a percentage of the media or the card width|
|height_percentage|Float|The height of the area's rectangle, as a percentage of the media or the card height|
|rotation_angle|Float|The clockwise rotation angle of the rectangle, in degrees; 0-360|
|corner_radius_percentage|Float|The radius of the rectangle corner rounding, as a percentage of the media or the card width|

<!-- hew:origin /bots/api/types/audio.md -->
# Audio

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Audio](/bots/api#audio).

This object represents an audio file to be treated as music by the Telegram clients.

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|duration|Integer|Duration of the audio in seconds as defined by the sender|
|performer|String|*Optional*. Performer of the audio as defined by the sender or by audio tags|
|title|String|*Optional*. Title of the audio as defined by the sender or by audio tags|
|file_name|String|*Optional*. Original filename as defined by the sender|
|mime_type|String|*Optional*. MIME type of the file as defined by the sender|
|file_size|Integer|*Optional*. File size in bytes. It can be bigger than 2^31 and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this value.|
|thumbnail|[PhotoSize](/bots/api/types/photosize.md)|*Optional*. Thumbnail of the album cover to which the music file belongs|

<!-- hew:origin /bots/api/types/backgroundfill.md -->
# BackgroundFill

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundFill](/bots/api#backgroundfill).

This object describes the way a background is filled based on the selected colors. Currently, it can be one of

* [BackgroundFillSolid](/bots/api/types/backgroundfillsolid.md)
* [BackgroundFillGradient](/bots/api/types/backgroundfillgradient.md)
* [BackgroundFillFreeformGradient](/bots/api/types/backgroundfillfreeformgradient.md)

<!-- hew:origin /bots/api/types/backgroundfillfreeformgradient.md -->
# BackgroundFillFreeformGradient

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundFillFreeformGradient](/bots/api#backgroundfillfreeformgradient).

The background is a freeform gradient that rotates after every message in the chat.

|Field|Type|Description|
|-----------|
|type|String|Type of the background fill, always "freeform_gradient"|
|colors|Array of Integer|A list of the 3 or 4 base colors that are used to generate the freeform gradient in the RGB24 format|

<!-- hew:origin /bots/api/types/backgroundfillgradient.md -->
# BackgroundFillGradient

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundFillGradient](/bots/api#backgroundfillgradient).

The background is a gradient fill.

|Field|Type|Description|
|-----------|
|type|String|Type of the background fill, always "gradient"|
|top_color|Integer|Top color of the gradient in the RGB24 format|
|bottom_color|Integer|Bottom color of the gradient in the RGB24 format|
|rotation_angle|Integer|Clockwise rotation angle of the background fill in degrees; 0-359|

<!-- hew:origin /bots/api/types/backgroundfillsolid.md -->
# BackgroundFillSolid

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundFillSolid](/bots/api#backgroundfillsolid).

The background is filled using the selected color.

|Field|Type|Description|
|-----------|
|type|String|Type of the background fill, always "solid"|
|color|Integer|The color of the background fill in the RGB24 format|

<!-- hew:origin /bots/api/types/backgroundtype.md -->
# BackgroundType

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundType](/bots/api#backgroundtype).

This object describes the type of a background. Currently, it can be one of

* [BackgroundTypeFill](/bots/api/types/backgroundtypefill.md)
* [BackgroundTypeWallpaper](/bots/api/types/backgroundtypewallpaper.md)
* [BackgroundTypePattern](/bots/api/types/backgroundtypepattern.md)
* [BackgroundTypeChatTheme](/bots/api/types/backgroundtypechattheme.md)

<!-- hew:origin /bots/api/types/backgroundtypechattheme.md -->
# BackgroundTypeChatTheme

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundTypeChatTheme](/bots/api#backgroundtypechattheme).

The background is taken directly from a built-in chat theme.

|Field|Type|Description|
|-----------|
|type|String|Type of the background, always "chat_theme"|
|theme_name|String|Name of the chat theme, which is usually an emoji|

<!-- hew:origin /bots/api/types/backgroundtypefill.md -->
# BackgroundTypeFill

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundTypeFill](/bots/api#backgroundtypefill).

The background is automatically filled based on the selected colors.

|Field|Type|Description|
|-----------|
|type|String|Type of the background, always "fill"|
|fill|[BackgroundFill](/bots/api/types/backgroundfill.md)|The background fill|
|dark_theme_dimming|Integer|Dimming of the background in dark themes, as a percentage; 0-100|

<!-- hew:origin /bots/api/types/backgroundtypepattern.md -->
# BackgroundTypePattern

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundTypePattern](/bots/api#backgroundtypepattern).

The background is a .PNG or .TGV (gzipped subset of SVG with MIME type "application/x-tgwallpattern") pattern to be combined with the background fill chosen by the user.

|Field|Type|Description|
|-----------|
|type|String|Type of the background, always "pattern"|
|document|[Document](/bots/api/types/document.md)|Document with the pattern|
|fill|[BackgroundFill](/bots/api/types/backgroundfill.md)|The background fill that is combined with the pattern|
|intensity|Integer|Intensity of the pattern when it is shown above the filled background; 0-100|
|is_inverted|True|*Optional*. *True*, if the background fill must be applied only to the pattern itself. All other pixels are black in this case. For dark themes only.|
|is_moving|True|*Optional*. *True*, if the background moves slightly when the device is tilted|

<!-- hew:origin /bots/api/types/backgroundtypewallpaper.md -->
# BackgroundTypeWallpaper

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BackgroundTypeWallpaper](/bots/api#backgroundtypewallpaper).

The background is a wallpaper in the JPEG format.

|Field|Type|Description|
|-----------|
|type|String|Type of the background, always "wallpaper"|
|document|[Document](/bots/api/types/document.md)|Document with the wallpaper|
|dark_theme_dimming|Integer|Dimming of the background in dark themes, as a percentage; 0-100|
|is_blurred|True|*Optional*. *True*, if the wallpaper is downscaled to fit in a 450x450 square and then box-blurred with radius 12|
|is_moving|True|*Optional*. *True*, if the background moves slightly when the device is tilted|

<!-- hew:origin /bots/api/types/birthdate.md -->
# Birthdate

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Birthdate](/bots/api#birthdate).

Describes the birthdate of a user.

|Field|Type|Description|
|-----------|
|day|Integer|Day of the user's birth; 1-31|
|month|Integer|Month of the user's birth; 1-12|
|year|Integer|*Optional*. Year of the user's birth|

<!-- hew:origin /bots/api/types/botaccesssettings.md -->
# BotAccessSettings

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotAccessSettings](/bots/api#botaccesssettings).

This object describes the access settings of a bot.

|Field|Type|Description|
|-----------|
|is_access_restricted|Boolean|*True*, if only selected users can access the bot. The bot's owner can always access it.|
|added_users|Array of [User](/bots/api/types/user.md)|*Optional*. The list of other users who have access to the bot if the access is restricted|

<!-- hew:origin /bots/api/types/botcommand.md -->
# BotCommand

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommand](/bots/api#botcommand).

This object represents a bot command.

|Field|Type|Description|
|-----------|
|command|String|Text of the command; 1-32 characters. Can contain only lowercase English letters, digits and underscores.|
|description|String|Description of the command; 1-256 characters|
|is_ephemeral|Boolean|*Optional*. *True*, if the command sends an ephemeral message, which can be seen only by the sender of the message and the bot|

<!-- hew:origin /bots/api/types/botcommandscope.md -->
# BotCommandScope

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommandScope](/bots/api#botcommandscope).

This object represents the scope to which bot commands are applied. Currently, the following 7 scopes are supported:

* [BotCommandScopeDefault](/bots/api/types/botcommandscopedefault.md)
* [BotCommandScopeAllPrivateChats](/bots/api/types/botcommandscopeallprivatechats.md)
* [BotCommandScopeAllGroupChats](/bots/api/types/botcommandscopeallgroupchats.md)
* [BotCommandScopeAllChatAdministrators](/bots/api/types/botcommandscopeallchatadministrators.md)
* [BotCommandScopeChat](/bots/api/types/botcommandscopechat.md)
* [BotCommandScopeChatAdministrators](/bots/api/types/botcommandscopechatadministrators.md)
* [BotCommandScopeChatMember](/bots/api/types/botcommandscopechatmember.md)

<!-- hew:origin /bots/api/types/botcommandscopeallchatadministrators.md -->
# BotCommandScopeAllChatAdministrators

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommandScopeAllChatAdministrators](/bots/api#botcommandscopeallchatadministrators).

Represents the [scope](/bots/api/types/botcommandscope.md) of bot commands, covering all group and supergroup chat administrators.

|Field|Type|Description|
|-----------|
|type|String|Scope type, must be *all_chat_administrators*|

<!-- hew:origin /bots/api/types/botcommandscopeallgroupchats.md -->
# BotCommandScopeAllGroupChats

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommandScopeAllGroupChats](/bots/api#botcommandscopeallgroupchats).

Represents the [scope](/bots/api/types/botcommandscope.md) of bot commands, covering all group and supergroup chats.

|Field|Type|Description|
|-----------|
|type|String|Scope type, must be *all_group_chats*|

<!-- hew:origin /bots/api/types/botcommandscopeallprivatechats.md -->
# BotCommandScopeAllPrivateChats

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommandScopeAllPrivateChats](/bots/api#botcommandscopeallprivatechats).

Represents the [scope](/bots/api/types/botcommandscope.md) of bot commands, covering all private chats.

|Field|Type|Description|
|-----------|
|type|String|Scope type, must be *all_private_chats*|

<!-- hew:origin /bots/api/types/botcommandscopechat.md -->
# BotCommandScopeChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommandScopeChat](/bots/api#botcommandscopechat).

Represents the [scope](/bots/api/types/botcommandscope.md) of bot commands, covering a specific chat.

|Field|Type|Description|
|-----------|
|type|String|Scope type, must be *chat*|
|chat_id|Integer or String|Unique identifier for the target chat or username of the target supergroup in the format `@username`. Channel direct messages chats and channel chats aren't supported.|

<!-- hew:origin /bots/api/types/botcommandscopechatadministrators.md -->
# BotCommandScopeChatAdministrators

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommandScopeChatAdministrators](/bots/api#botcommandscopechatadministrators).

Represents the [scope](/bots/api/types/botcommandscope.md) of bot commands, covering all administrators of a specific group or supergroup chat.

|Field|Type|Description|
|-----------|
|type|String|Scope type, must be *chat_administrators*|
|chat_id|Integer or String|Unique identifier for the target chat or username of the target supergroup in the format `@username`. Channel direct messages chats and channel chats aren't supported.|

<!-- hew:origin /bots/api/types/botcommandscopechatmember.md -->
# BotCommandScopeChatMember

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommandScopeChatMember](/bots/api#botcommandscopechatmember).

Represents the [scope](/bots/api/types/botcommandscope.md) of bot commands, covering a specific member of a group or supergroup chat.

|Field|Type|Description|
|-----------|
|type|String|Scope type, must be *chat_member*|
|chat_id|Integer or String|Unique identifier for the target chat or username of the target supergroup in the format `@username`. Channel direct messages chats and channel chats aren't supported.|
|user_id|Integer|Unique identifier of the target user|

<!-- hew:origin /bots/api/types/botcommandscopedefault.md -->
# BotCommandScopeDefault

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotCommandScopeDefault](/bots/api#botcommandscopedefault).

Represents the default [scope](/bots/api/types/botcommandscope.md) of bot commands. Default commands are used if no commands with a [narrower scope](/bots/api.md#determining-list-of-commands) are specified for the user.

|Field|Type|Description|
|-----------|
|type|String|Scope type, must be *default*|

<!-- hew:origin /bots/api/types/botdescription.md -->
# BotDescription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotDescription](/bots/api#botdescription).

This object represents the bot's description.

|Field|Type|Description|
|-----------|
|description|String|The bot's description|

<!-- hew:origin /bots/api/types/botfullinfo.md -->
# BotFullInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotFullInfo](/bots/api#botfullinfo).

This object contains full information about the bot itself.

|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier for this bot. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a 64-bit integer or double-precision float type is safe for storing this identifier.|
|is_bot|True|Always *True*|
|first_name|String|Bot's first name|
|username|String|*Optional*. Bot's username|
|active_usernames|Array of String|*Optional*. If non-empty, the list of all [active usernames](https://telegram.org/blog/topics-in-groups-collectible-usernames#collectible-usernames) of the bot|
|can_join_groups|Boolean|*True*, if the bot can be added to groups|
|can_read_all_group_messages|Boolean|*True*, if [privacy mode](/bots/features.md#privacy-mode) is disabled for the bot|
|supports_guest_queries|Boolean|*True*, if the bot supports guest queries from chats it is not a member of|
|supports_inline_queries|Boolean|*True*, if the bot supports inline queries|
|inline_query_placeholder|String|*Optional*. Placeholder for inline queries, which is shown in the input field after the bot's username; omitted if the default placeholder is used|
|needs_inline_query_location|Boolean|*True*, if the bot requests the location of the user with every inline query|
|can_connect_to_business|Boolean|*True*, if the bot can be connected to a user account to manage it|
|has_main_web_app|Boolean|*True*, if the bot has a main Web App|
|has_topics_enabled|Boolean|*True*, if the bot has forum topic mode enabled in private chats|
|allows_users_to_create_topics|Boolean|*True*, if the bot allows users to create and delete topics in private chats|
|has_topic_sidebar|Boolean|*True*, if topics in private chats with the bot are shown in a sidebar|
|can_manage_bots|Boolean|*True*, if other bots can be created to be controlled by the bot|
|supports_join_request_queries|Boolean|*True*, if the bot supports join request queries and can be assigned to process them|

<!-- hew:origin /bots/api/types/botname.md -->
# BotName

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotName](/bots/api#botname).

This object represents the bot's name.

|Field|Type|Description|
|-----------|
|name|String|The bot's name|

<!-- hew:origin /bots/api/types/botshortdescription.md -->
# BotShortDescription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotShortDescription](/bots/api#botshortdescription).

This object represents the bot's short description.

|Field|Type|Description|
|-----------|
|short_description|String|The bot's short description|

<!-- hew:origin /bots/api/types/botsubscriptionupdated.md -->
# BotSubscriptionUpdated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BotSubscriptionUpdated](/bots/api#botsubscriptionupdated).

This object contains information about changes to a user payment subscription toward the current bot.

|Field|Type|Description|
|-----------|
|user|[User](/bots/api/types/user.md)|User who subscribed for payments toward the bot|
|invoice_payload|String|Bot-specified invoice payload|
|state|String|The new state of the subscription. Currently, it can be one of "canceled" if the user canceled the subscription, "active" if the user re-enabled a previously canceled subscription, or "failed" if payment for the subscription failed.|

<!-- hew:origin /bots/api/types/businessbotrights.md -->
# BusinessBotRights

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BusinessBotRights](/bots/api#businessbotrights).

Represents the rights of a business bot.

|Field|Type|Description|
|-----------|
|can_reply|True|*Optional*. *True*, if the bot can send and edit messages in the private chats that had incoming messages in the last 24 hours|
|can_read_messages|True|*Optional*. *True*, if the bot can mark incoming private messages as read|
|can_delete_sent_messages|True|*Optional*. *True*, if the bot can delete messages sent by the bot|
|can_delete_all_messages|True|*Optional*. *True*, if the bot can delete all private messages in managed chats|
|can_edit_name|True|*Optional*. *True*, if the bot can edit the first and last name of the business account|
|can_edit_bio|True|*Optional*. *True*, if the bot can edit the bio of the business account|
|can_edit_profile_photo|True|*Optional*. *True*, if the bot can edit the profile photo of the business account|
|can_edit_username|True|*Optional*. *True*, if the bot can edit the username of the business account|
|can_change_gift_settings|True|*Optional*. *True*, if the bot can change the privacy settings pertaining to gifts for the business account|
|can_view_gifts_and_stars|True|*Optional*. *True*, if the bot can view gifts and the amount of Telegram Stars owned by the business account|
|can_convert_gifts_to_stars|True|*Optional*. *True*, if the bot can convert regular gifts owned by the business account to Telegram Stars|
|can_transfer_and_upgrade_gifts|True|*Optional*. *True*, if the bot can transfer and upgrade gifts owned by the business account|
|can_transfer_stars|True|*Optional*. *True*, if the bot can transfer Telegram Stars received by the business account to its own account, or use them to upgrade and transfer gifts|
|can_manage_stories|True|*Optional*. *True*, if the bot can post, edit and delete stories on behalf of the business account|

<!-- hew:origin /bots/api/types/businessconnection.md -->
# BusinessConnection

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BusinessConnection](/bots/api#businessconnection).

Describes the connection of the bot with a business account.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier of the business connection|
|user|[User](/bots/api/types/user.md)|Business account user that created the business connection|
|user_chat_id|Integer|Identifier of a private chat with the user who created the business connection. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a 64-bit integer or double-precision float type is safe for storing this identifier.|
|date|Integer|Date the connection was established in Unix time|
|rights|[BusinessBotRights](/bots/api/types/businessbotrights.md)|*Optional*. Rights of the business bot|
|is_enabled|Boolean|*True*, if the connection is active|

<!-- hew:origin /bots/api/types/businessintro.md -->
# BusinessIntro

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BusinessIntro](/bots/api#businessintro).

Contains information about the start page settings of a Telegram Business account.

|Field|Type|Description|
|-----------|
|title|String|*Optional*. Title text of the business intro|
|message|String|*Optional*. Message text of the business intro|
|sticker|[Sticker](/bots/api/types/sticker.md)|*Optional*. Sticker of the business intro|

<!-- hew:origin /bots/api/types/businesslocation.md -->
# BusinessLocation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BusinessLocation](/bots/api#businesslocation).

Contains information about the location of a Telegram Business account.

|Field|Type|Description|
|-----------|
|address|String|Address of the business|
|location|[Location](/bots/api/types/location.md)|*Optional*. Location of the business|

<!-- hew:origin /bots/api/types/businessmessagesdeleted.md -->
# BusinessMessagesDeleted

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BusinessMessagesDeleted](/bots/api#businessmessagesdeleted).

This object is received when messages are deleted from a connected business account.

|Field|Type|Description|
|-----------|
|business_connection_id|String|Unique identifier of the business connection|
|chat|[Chat](/bots/api/types/chat.md)|Information about a chat in the business account. The bot may not have access to the chat or the corresponding user.|
|message_ids|Array of Integer|The list of identifiers of deleted messages in the chat of the business account|

<!-- hew:origin /bots/api/types/businessopeninghours.md -->
# BusinessOpeningHours

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BusinessOpeningHours](/bots/api#businessopeninghours).

Describes the opening hours of a business.

|Field|Type|Description|
|-----------|
|time_zone_name|String|Unique name of the time zone for which the opening hours are defined|
|opening_hours|Array of [BusinessOpeningHoursInterval](/bots/api/types/businessopeninghoursinterval.md)|List of time intervals describing business opening hours|

<!-- hew:origin /bots/api/types/businessopeninghoursinterval.md -->
# BusinessOpeningHoursInterval

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [BusinessOpeningHoursInterval](/bots/api#businessopeninghoursinterval).

Describes an interval of time during which a business is open.

|Field|Type|Description|
|-----------|
|opening_minute|Integer|The minute's sequence number in a week, starting on Monday, marking the start of the time interval during which the business is open; 0 - 7 \* 24 \* 60|
|closing_minute|Integer|The minute's sequence number in a week, starting on Monday, marking the end of the time interval during which the business is open; 0 - 8 \* 24 \* 60|

<!-- hew:origin /bots/api/types/callbackgame.md -->
# CallbackGame

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [CallbackGame](/bots/api#callbackgame).

A placeholder, currently holds no information. Use [BotFather](https://t.me/botfather) to set up your game.

<!-- hew:origin /bots/api/types/callbackquery.md -->
# CallbackQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [CallbackQuery](/bots/api#callbackquery).

This object represents an incoming callback query from a callback button in an [inline keyboard](/bots/features.md#inline-keyboards) or in a [rich message](/bots/api/types/richmessage.md). If the button that originated the query belongs to a message sent by the bot, the field *message* will be present, unless the field *inline_message_id* is used instead as specified by the parameter *callback_query_mode* of the method [setMySettings](/bots/api/methods/setmysettings.md). If the button belongs to a message sent via the bot (in [inline mode](/bots/api.md#inline-mode)), the field *inline_message_id* will be present. Exactly one of the fields *data* or *game_short_name* will be present.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier for this query|
|from|[User](/bots/api/types/user.md)|Sender|
|message|[MaybeInaccessibleMessage](/bots/api/types/maybeinaccessiblemessage.md)|*Optional*. Message sent by the bot with the callback button that originated the query|
|inline_message_id|String|*Optional*. Identifier of the message sent via the bot in inline mode, that originated the query. Can also be present for messages sent by the bot, depending on the parameter *callback_query_mode* of the method [setMySettings](/bots/api/methods/setmysettings.md).|
|chat_instance|String|Global identifier, uniquely corresponding to the chat to which the message with the callback button was sent. Useful for high scores in [games](/bots/api.md#games).|
|data|String|*Optional*. Data associated with the callback button. Be aware that the message that originated the query can contain no callback buttons with this data.|
|game_short_name|String|*Optional*. Short name of a [Game](/bots/api/types/game.md) to be returned, serves as the unique identifier for the game|

>**NOTE:** After the user presses a callback button, Telegram clients will display a progress bar until you call [answerCallbackQuery](/bots/api/methods/answercallbackquery.md). It is, therefore, necessary to react by calling [answerCallbackQuery](/bots/api/methods/answercallbackquery.md) even if no notification to the user is needed (e.g., without specifying any of the optional parameters).

<!-- hew:origin /bots/api/types/chat.md -->
# Chat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Chat](/bots/api#chat).

This object represents a chat.

|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier for this chat. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this identifier.|
|type|String|Type of the chat, can be either "private", "group", "supergroup" or "channel"|
|title|String|*Optional*. Title, for supergroups, channels and group chats|
|username|String|*Optional*. Username, for private chats, supergroups and channels if available|
|first_name|String|*Optional*. First name of the other party in a private chat|
|last_name|String|*Optional*. Last name of the other party in a private chat|
|is_forum|True|*Optional*. *True*, if the supergroup chat is a forum (has [topics](https://telegram.org/blog/topics-in-groups-collectible-usernames#topics-in-groups) enabled)|
|is_direct_messages|True|*Optional*. *True*, if the chat is the direct messages chat of a channel|

<!-- hew:origin /bots/api/types/chatadministratorrights.md -->
# ChatAdministratorRights

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatAdministratorRights](/bots/api#chatadministratorrights).

Represents the rights of an administrator in a chat.

|Field|Type|Description|
|-----------|
|is_anonymous|Boolean|*True*, if the user's presence in the chat is hidden|
|can_manage_chat|Boolean|*True*, if the administrator can access the chat event log, get boost list, see hidden supergroup and channel members, report spam messages, ignore slow mode, and send messages to the chat without paying Telegram Stars. Implied by any other administrator privilege.|
|can_delete_messages|Boolean|*True*, if the administrator can delete messages of other users|
|can_manage_video_chats|Boolean|*True*, if the administrator can manage video chats|
|can_restrict_members|Boolean|*True*, if the administrator can restrict, ban or unban chat members, or access supergroup statistics|
|can_promote_members|Boolean|*True*, if the administrator can add new administrators with a subset of their own privileges or demote administrators that they have promoted, directly or indirectly (promoted by administrators that were appointed by the user)|
|can_change_info|Boolean|*True*, if the user is allowed to change the chat title, photo and other settings|
|can_invite_users|Boolean|*True*, if the user is allowed to invite new users to the chat|
|can_post_stories|Boolean|*True*, if the administrator can post stories to the chat|
|can_edit_stories|Boolean|*True*, if the administrator can edit stories posted by other users, post stories to the chat page, pin chat stories, and access the chat's story archive|
|can_delete_stories|Boolean|*True*, if the administrator can delete stories posted by other users|
|can_post_messages|Boolean|*Optional*. *True*, if the administrator can post messages in the channel, approve suggested posts, or access channel statistics; for channels only|
|can_edit_messages|Boolean|*Optional*. *True*, if the administrator can edit messages of other users and can pin messages; for channels only|
|can_pin_messages|Boolean|*Optional*. *True*, if the user is allowed to pin messages; for groups and supergroups only|
|can_manage_topics|Boolean|*Optional*. *True*, if the user is allowed to create, rename, close, and reopen forum topics; for supergroups only|
|can_manage_direct_messages|Boolean|*Optional*. *True*, if the administrator can manage direct messages of the channel and decline suggested posts; for channels only|
|can_manage_tags|Boolean|*Optional*. *True*, if the administrator can edit the tags of regular members; for groups and supergroups only|
|can_send_welcome_messages|Boolean|*True*, if the administrator can manage chat welcome messages or directly send them in the case of bots|

<!-- hew:origin /bots/api/types/chatbackground.md -->
# ChatBackground

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBackground](/bots/api#chatbackground).

This object represents a chat background.

|Field|Type|Description|
|-----------|
|type|[BackgroundType](/bots/api/types/backgroundtype.md)|Type of the background|

<!-- hew:origin /bots/api/types/chatboost.md -->
# ChatBoost

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBoost](/bots/api#chatboost).

This object contains information about a chat boost.

|Field|Type|Description|
|-----------|
|boost_id|String|Unique identifier of the boost|
|add_date|Integer|Point in time (Unix timestamp) when the chat was boosted|
|expiration_date|Integer|Point in time (Unix timestamp) when the boost will automatically expire, unless the booster's Telegram Premium subscription is prolonged|
|source|[ChatBoostSource](/bots/api/types/chatboostsource.md)|Source of the added boost|

<!-- hew:origin /bots/api/types/chatboostadded.md -->
# ChatBoostAdded

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBoostAdded](/bots/api#chatboostadded).

This object represents a service message about a user boosting a chat.

|Field|Type|Description|
|-----------|
|boost_count|Integer|Number of boosts added by the user|

<!-- hew:origin /bots/api/types/chatboostremoved.md -->
# ChatBoostRemoved

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBoostRemoved](/bots/api#chatboostremoved).

This object represents a boost removed from a chat.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|Chat which was boosted|
|boost_id|String|Unique identifier of the boost|
|remove_date|Integer|Point in time (Unix timestamp) when the boost was removed|
|source|[ChatBoostSource](/bots/api/types/chatboostsource.md)|Source of the removed boost|

<!-- hew:origin /bots/api/types/chatboostsource.md -->
# ChatBoostSource

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBoostSource](/bots/api#chatboostsource).

This object describes the source of a chat boost. It can be one of

* [ChatBoostSourcePremium](/bots/api/types/chatboostsourcepremium.md)
* [ChatBoostSourceGiftCode](/bots/api/types/chatboostsourcegiftcode.md)
* [ChatBoostSourceGiveaway](/bots/api/types/chatboostsourcegiveaway.md)

<!-- hew:origin /bots/api/types/chatboostsourcegiftcode.md -->
# ChatBoostSourceGiftCode

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBoostSourceGiftCode](/bots/api#chatboostsourcegiftcode).

The boost was obtained by the creation of Telegram Premium gift codes to boost a chat. Each such code boosts the chat 4 times for the duration of the corresponding Telegram Premium subscription.

|Field|Type|Description|
|-----------|
|source|String|Source of the boost, always "gift_code"|
|user|[User](/bots/api/types/user.md)|User for whom the gift code was created|

<!-- hew:origin /bots/api/types/chatboostsourcegiveaway.md -->
# ChatBoostSourceGiveaway

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBoostSourceGiveaway](/bots/api#chatboostsourcegiveaway).

The boost was obtained by the creation of a Telegram Premium or a Telegram Star giveaway. This boosts the chat 4 times for the duration of the corresponding Telegram Premium subscription for Telegram Premium giveaways and *prize_star_count* / 500 times for one year for Telegram Star giveaways.

|Field|Type|Description|
|-----------|
|source|String|Source of the boost, always "giveaway"|
|giveaway_message_id|Integer|Identifier of a message in the chat with the giveaway; the message could have been deleted already. May be 0 if the message isn't sent yet.|
|user|[User](/bots/api/types/user.md)|*Optional*. User that won the prize in the giveaway if any; for Telegram Premium giveaways only|
|prize_star_count|Integer|*Optional*. The number of Telegram Stars to be split between giveaway winners; for Telegram Star giveaways only|
|is_unclaimed|True|*Optional*. *True*, if the giveaway was completed, but there was no user to win the prize|

<!-- hew:origin /bots/api/types/chatboostsourcepremium.md -->
# ChatBoostSourcePremium

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBoostSourcePremium](/bots/api#chatboostsourcepremium).

The boost was obtained by subscribing to Telegram Premium or by gifting a Telegram Premium subscription to another user.

|Field|Type|Description|
|-----------|
|source|String|Source of the boost, always "premium"|
|user|[User](/bots/api/types/user.md)|User that boosted the chat|

<!-- hew:origin /bots/api/types/chatboostupdated.md -->
# ChatBoostUpdated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatBoostUpdated](/bots/api#chatboostupdated).

This object represents a boost added to a chat or changed.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|Chat which was boosted|
|boost|[ChatBoost](/bots/api/types/chatboost.md)|Information about the chat boost|

<!-- hew:origin /bots/api/types/chatfullinfo.md -->
# ChatFullInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatFullInfo](/bots/api#chatfullinfo).

This object contains full information about a chat.

|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier for this chat. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this identifier.|
|type|String|Type of the chat, can be either "private", "group", "supergroup" or "channel"|
|title|String|*Optional*. Title, for supergroups, channels and group chats|
|username|String|*Optional*. Username, for private chats, supergroups and channels if available|
|first_name|String|*Optional*. First name of the other party in a private chat|
|last_name|String|*Optional*. Last name of the other party in a private chat|
|is_forum|True|*Optional*. *True*, if the supergroup chat is a forum (has [topics](https://telegram.org/blog/topics-in-groups-collectible-usernames#topics-in-groups) enabled)|
|is_direct_messages|True|*Optional*. *True*, if the chat is the direct messages chat of a channel|
|accent_color_id|Integer|Identifier of the accent color for the chat name and backgrounds of the chat photo, reply header, and link preview. See [accent colors](/bots/api.md#accent-colors) for more details.|
|max_reaction_count|Integer|The maximum number of reactions that can be set on a message in the chat|
|photo|[ChatPhoto](/bots/api/types/chatphoto.md)|*Optional*. Chat photo|
|active_usernames|Array of String|*Optional*. If non-empty, the list of all [active chat usernames](https://telegram.org/blog/topics-in-groups-collectible-usernames#collectible-usernames); for private chats, supergroups and channels|
|birthdate|[Birthdate](/bots/api/types/birthdate.md)|*Optional*. For private chats, the date of birth of the user|
|business_intro|[BusinessIntro](/bots/api/types/businessintro.md)|*Optional*. For private chats with business accounts, the intro of the business|
|business_location|[BusinessLocation](/bots/api/types/businesslocation.md)|*Optional*. For private chats with business accounts, the location of the business|
|business_opening_hours|[BusinessOpeningHours](/bots/api/types/businessopeninghours.md)|*Optional*. For private chats with business accounts, the opening hours of the business|
|personal_chat|[Chat](/bots/api/types/chat.md)|*Optional*. For private chats, the personal channel of the user|
|parent_chat|[Chat](/bots/api/types/chat.md)|*Optional*. Information about the corresponding channel chat; for direct messages chats only|
|available_reactions|Array of [ReactionType](/bots/api/types/reactiontype.md)|*Optional*. List of available reactions allowed in the chat. If omitted, then all [emoji reactions](/bots/api/types/reactiontypeemoji.md) are allowed.|
|background_custom_emoji_id|String|*Optional*. Custom emoji identifier of the emoji chosen by the chat for the reply header and link preview background|
|profile_accent_color_id|Integer|*Optional*. Identifier of the accent color for the chat's profile background. See [profile accent colors](/bots/api.md#profile-accent-colors) for more details.|
|profile_background_custom_emoji_id|String|*Optional*. Custom emoji identifier of the emoji chosen by the chat for its profile background|
|emoji_status_custom_emoji_id|String|*Optional*. Custom emoji identifier of the emoji status of the chat or the other party in a private chat|
|emoji_status_expiration_date|Integer|*Optional*. Expiration date of the emoji status of the chat or the other party in a private chat, in Unix time, if any|
|bio|String|*Optional*. Bio of the other party in a private chat|
|has_private_forwards|True|*Optional*. *True*, if the privacy settings of the other party in the private chat allow using `tg://user?id=<user_id>` links only in chats with the user|
|has_restricted_voice_and_video_messages|True|*Optional*. *True*, if the privacy settings of the other party restrict sending voice and video note messages in the private chat|
|join_to_send_messages|True|*Optional*. *True*, if users need to join the supergroup before they can send messages|
|join_by_request|True|*Optional*. *True*, if all users directly joining the supergroup without using an invite link need to be approved by supergroup administrators|
|description|String|*Optional*. Description, for groups, supergroups and channel chats|
|invite_link|String|*Optional*. Primary invite link, for groups, supergroups and channel chats|
|pinned_message|[Message](/bots/api/types/message.md)|*Optional*. The most recent pinned message (by sending date)|
|permissions|[ChatPermissions](/bots/api/types/chatpermissions.md)|*Optional*. Default chat member permissions, for groups and supergroups|
|accepted_gift_types|[AcceptedGiftTypes](/bots/api/types/acceptedgifttypes.md)|Information about types of gifts that are accepted by the chat or by the corresponding user for private chats|
|can_send_paid_media|True|*Optional*. *True*, if paid media messages can be sent or forwarded to the channel chat. The field is available only for channel chats.|
|slow_mode_delay|Integer|*Optional*. For supergroups, the minimum allowed delay between consecutive messages sent by each unprivileged user; in seconds|
|unrestrict_boost_count|Integer|*Optional*. For supergroups, the minimum number of boosts that a non-administrator user needs to add in order to ignore slow mode and chat permissions|
|message_auto_delete_time|Integer|*Optional*. The time after which all messages sent to the chat will be automatically deleted; in seconds|
|has_aggressive_anti_spam_enabled|True|*Optional*. *True*, if aggressive anti-spam checks are enabled in the supergroup. The field is only available to chat administrators.|
|has_hidden_members|True|*Optional*. *True*, if non-administrators can only get the list of bots and administrators in the chat|
|has_protected_content|True|*Optional*. *True*, if messages from the chat can't be forwarded to other chats|
|has_visible_history|True|*Optional*. *True*, if new chat members will have access to old messages; available only to chat administrators|
|sticker_set_name|String|*Optional*. For supergroups, name of the group sticker set|
|can_set_sticker_set|True|*Optional*. *True*, if the bot can change the group sticker set|
|custom_emoji_sticker_set_name|String|*Optional*. For supergroups, the name of the group's custom emoji sticker set. Custom emoji from this set can be used by all users and bots in the group.|
|linked_chat_id|Integer|*Optional*. Unique identifier for the linked chat, i.e. the discussion group identifier for a channel and vice versa; for supergroups and channel chats. This identifier may be greater than 32 bits and some programming languages may have difficulty/silent defects in interpreting it. But it is smaller than 52 bits, so a signed 64-bit integer or double-precision float type is safe for storing this identifier.|
|location|[ChatLocation](/bots/api/types/chatlocation.md)|*Optional*. For supergroups, the location to which the supergroup is connected|
|rating|[UserRating](/bots/api/types/userrating.md)|*Optional*. For private chats, the rating of the user if any|
|first_profile_audio|[Audio](/bots/api/types/audio.md)|*Optional*. For private chats, the first audio added to the profile of the user|
|unique_gift_colors|[UniqueGiftColors](/bots/api/types/uniquegiftcolors.md)|*Optional*. The color scheme based on a unique gift that must be used for the chat's name, message replies and link previews|
|paid_message_star_count|Integer|*Optional*. The number of Telegram Stars a general user has to pay to send a message to the chat|
|guard_bot|[User](/bots/api/types/user.md)|*Optional*. The bot that processes join request queries in the chat. The field is only available to chat administrators.|
|community|[Community](/bots/api/types/community.md)|*Optional*. The [Community](/bots/api/types/community.md) to which the chat belongs|
|ton_wallet_card|[TonWalletCard](/bots/api/types/tonwalletcard.md)|*Optional*. For private chats, the TON wallet card of the user, which is shown on their profile page|
|share_theme|[ChatShareTheme](/bots/api/types/chatsharetheme.md)|*Optional*. For private chats, supergroups and channels, the theme of the screen for sharing a link to the user or the chat; omitted if the default theme is used|

<!-- hew:origin /bots/api/types/chatinvitelink.md -->
# ChatInviteLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatInviteLink](/bots/api#chatinvitelink).

Represents an invite link for a chat.

|Field|Type|Description|
|-----------|
|invite_link|String|The invite link. If the link was created by another chat administrator, then the second part of the link will be replaced with "...".|
|creator|[User](/bots/api/types/user.md)|Creator of the link|
|creates_join_request|Boolean|*True*, if users joining the chat via the link need to be approved by chat administrators|
|is_primary|Boolean|*True*, if the link is primary|
|is_revoked|Boolean|*True*, if the link is revoked|
|name|String|*Optional*. Invite link name|
|expire_date|Integer|*Optional*. Point in time (Unix timestamp) when the link will expire or has expired|
|member_limit|Integer|*Optional*. The maximum number of users that can be members of the chat simultaneously after joining the chat via this invite link; 1-99999|
|pending_join_request_count|Integer|*Optional*. Number of pending join requests created using this link|
|subscription_period|Integer|*Optional*. The number of seconds the subscription will be active for before the next payment|
|subscription_price|Integer|*Optional*. The amount of Telegram Stars a user must pay initially and after each subsequent subscription period to be a member of the chat using the link|

<!-- hew:origin /bots/api/types/chatjoinrequest.md -->
# ChatJoinRequest

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatJoinRequest](/bots/api#chatjoinrequest).

Represents a join request sent to a chat.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|Chat to which the request was sent|
|from|[User](/bots/api/types/user.md)|User that sent the join request|
|user_chat_id|Integer|Identifier of a private chat with the user who sent the join request. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a 64-bit integer or double-precision float type is safe for storing this identifier. The bot can use this identifier for 5 minutes to send messages until the join request is processed, assuming no other administrator contacted the user.|
|date|Integer|Date the request was sent in Unix time|
|bio|String|*Optional*. Bio of the user|
|invite_link|[ChatInviteLink](/bots/api/types/chatinvitelink.md)|*Optional*. Chat invite link that was used by the user to send the join request|
|query_id|String|*Optional*. Identifier of the join request query; for bots assigned to process join requests only. If present, then the bot must call [sendChatJoinRequestWebApp](/bots/api/methods/sendchatjoinrequestwebapp.md) or directly call [answerChatJoinRequestQuery](/bots/api/methods/answerchatjoinrequestquery.md) within 10 seconds.|

<!-- hew:origin /bots/api/types/chatlocation.md -->
# ChatLocation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatLocation](/bots/api#chatlocation).

Represents a location to which a chat is connected.

|Field|Type|Description|
|-----------|
|location|[Location](/bots/api/types/location.md)|The location to which the supergroup is connected. Can't be a live location.|
|address|String|Location address; 1-64 characters, as defined by the chat owner|

<!-- hew:origin /bots/api/types/chatmember.md -->
# ChatMember

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatMember](/bots/api#chatmember).

This object contains information about one member of a chat. Currently, the following 6 types of chat members are supported:

* [ChatMemberOwner](/bots/api/types/chatmemberowner.md)
* [ChatMemberAdministrator](/bots/api/types/chatmemberadministrator.md)
* [ChatMemberMember](/bots/api/types/chatmembermember.md)
* [ChatMemberRestricted](/bots/api/types/chatmemberrestricted.md)
* [ChatMemberLeft](/bots/api/types/chatmemberleft.md)
* [ChatMemberBanned](/bots/api/types/chatmemberbanned.md)

<!-- hew:origin /bots/api/types/chatmemberadministrator.md -->
# ChatMemberAdministrator

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatMemberAdministrator](/bots/api#chatmemberadministrator).

Represents a [chat member](/bots/api/types/chatmember.md) that has some additional privileges.

|Field|Type|Description|
|-----------|
|status|String|The member's status in the chat, always "administrator"|
|user|[User](/bots/api/types/user.md)|Information about the user|
|can_be_edited|Boolean|*True*, if the bot is allowed to edit administrator privileges of that user|
|is_anonymous|Boolean|*True*, if the user's presence in the chat is hidden|
|can_manage_chat|Boolean|*True*, if the administrator can access the chat event log, get boost list, see hidden supergroup and channel members, report spam messages, ignore slow mode, and send messages to the chat without paying Telegram Stars. Implied by any other administrator privilege.|
|can_delete_messages|Boolean|*True*, if the administrator can delete messages of other users|
|can_manage_video_chats|Boolean|*True*, if the administrator can manage video chats|
|can_restrict_members|Boolean|*True*, if the administrator can restrict, ban or unban chat members, or access supergroup statistics|
|can_promote_members|Boolean|*True*, if the administrator can add new administrators with a subset of their own privileges or demote administrators that they have promoted, directly or indirectly (promoted by administrators that were appointed by the user)|
|can_change_info|Boolean|*True*, if the user is allowed to change the chat title, photo and other settings|
|can_invite_users|Boolean|*True*, if the user is allowed to invite new users to the chat|
|can_post_stories|Boolean|*True*, if the administrator can post stories to the chat|
|can_edit_stories|Boolean|*True*, if the administrator can edit stories posted by other users, post stories to the chat page, pin chat stories, and access the chat's story archive|
|can_delete_stories|Boolean|*True*, if the administrator can delete stories posted by other users|
|can_post_messages|Boolean|*Optional*. *True*, if the administrator can post messages in the channel, approve suggested posts, or access channel statistics; for channels only|
|can_edit_messages|Boolean|*Optional*. *True*, if the administrator can edit messages of other users and can pin messages; for channels only|
|can_pin_messages|Boolean|*Optional*. *True*, if the user is allowed to pin messages; for groups and supergroups only|
|can_manage_topics|Boolean|*Optional*. *True*, if the user is allowed to create, rename, close, and reopen forum topics; for supergroups only|
|can_manage_direct_messages|Boolean|*Optional*. *True*, if the administrator can manage direct messages of the channel and decline suggested posts; for channels only|
|can_manage_tags|Boolean|*Optional*. *True*, if the administrator can edit the tags of regular members; for groups and supergroups only|
|can_send_welcome_messages|Boolean|*True*, if the administrator can manage chat welcome messages or directly send them in the case of bots|
|custom_title|String|*Optional*. Custom title for this user|

<!-- hew:origin /bots/api/types/chatmemberbanned.md -->
# ChatMemberBanned

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatMemberBanned](/bots/api#chatmemberbanned).

Represents a [chat member](/bots/api/types/chatmember.md) that was banned in the chat and can't return to the chat or view chat messages.

|Field|Type|Description|
|-----------|
|status|String|The member's status in the chat, always "kicked"|
|user|[User](/bots/api/types/user.md)|Information about the user|
|until_date|Integer|Date when restrictions will be lifted for this user; Unix time. If 0, then the user is banned forever.|

<!-- hew:origin /bots/api/types/chatmemberleft.md -->
# ChatMemberLeft

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatMemberLeft](/bots/api#chatmemberleft).

Represents a [chat member](/bots/api/types/chatmember.md) that isn't currently a member of the chat, but may join it themselves.

|Field|Type|Description|
|-----------|
|status|String|The member's status in the chat, always "left"|
|user|[User](/bots/api/types/user.md)|Information about the user|

<!-- hew:origin /bots/api/types/chatmembermember.md -->
# ChatMemberMember

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatMemberMember](/bots/api#chatmembermember).

Represents a [chat member](/bots/api/types/chatmember.md) that has no additional privileges or restrictions.

|Field|Type|Description|
|-----------|
|status|String|The member's status in the chat, always "member"|
|tag|String|*Optional*. Tag of the member|
|user|[User](/bots/api/types/user.md)|Information about the user|
|until_date|Integer|*Optional*. Date when the user's subscription will expire; Unix time|

<!-- hew:origin /bots/api/types/chatmemberowner.md -->
# ChatMemberOwner

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatMemberOwner](/bots/api#chatmemberowner).

Represents a [chat member](/bots/api/types/chatmember.md) that owns the chat and has all administrator privileges.

|Field|Type|Description|
|-----------|
|status|String|The member's status in the chat, always "creator"|
|user|[User](/bots/api/types/user.md)|Information about the user|
|is_anonymous|Boolean|*True*, if the user's presence in the chat is hidden|
|custom_title|String|*Optional*. Custom title for this user|

<!-- hew:origin /bots/api/types/chatmemberrestricted.md -->
# ChatMemberRestricted

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatMemberRestricted](/bots/api#chatmemberrestricted).

Represents a [chat member](/bots/api/types/chatmember.md) that is under certain restrictions in the chat. Supergroups only.

|Field|Type|Description|
|-----------|
|status|String|The member's status in the chat, always "restricted"|
|tag|String|*Optional*. Tag of the member|
|user|[User](/bots/api/types/user.md)|Information about the user|
|is_member|Boolean|*True*, if the user is a member of the chat at the moment of the request|
|can_send_messages|Boolean|*True*, if the user is allowed to send text messages, rich messages, contacts, giveaways, giveaway winners, invoices, locations and venues|
|can_send_audios|Boolean|*True*, if the user is allowed to send audios|
|can_send_documents|Boolean|*True*, if the user is allowed to send documents|
|can_send_photos|Boolean|*True*, if the user is allowed to send photos|
|can_send_videos|Boolean|*True*, if the user is allowed to send videos|
|can_send_video_notes|Boolean|*True*, if the user is allowed to send video notes|
|can_send_voice_notes|Boolean|*True*, if the user is allowed to send voice notes|
|can_send_polls|Boolean|*True*, if the user is allowed to send polls and checklists|
|can_send_other_messages|Boolean|*True*, if the user is allowed to send animations, games, stickers, widgets and use inline bots|
|can_add_web_page_previews|Boolean|*True*, if the user is allowed to add web page previews to their messages|
|can_react_to_messages|Boolean|*True*, if the user is allowed to react to messages|
|can_edit_tag|Boolean|*True*, if the user is allowed to edit their own tag|
|can_change_info|Boolean|*True*, if the user is allowed to change the chat title, photo and other settings|
|can_invite_users|Boolean|*True*, if the user is allowed to invite new users to the chat|
|can_pin_messages|Boolean|*True*, if the user is allowed to pin messages|
|can_manage_topics|Boolean|*True*, if the user is allowed to create forum topics|
|until_date|Integer|Date when restrictions will be lifted for this user; Unix time. If 0, then the user is restricted forever.|

<!-- hew:origin /bots/api/types/chatmemberupdated.md -->
# ChatMemberUpdated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatMemberUpdated](/bots/api#chatmemberupdated).

This object represents changes in the status of a chat member.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|Chat the user belongs to|
|from|[User](/bots/api/types/user.md)|Performer of the action, which resulted in the change|
|date|Integer|Date the change was done in Unix time|
|old_chat_member|[ChatMember](/bots/api/types/chatmember.md)|Previous information about the chat member|
|new_chat_member|[ChatMember](/bots/api/types/chatmember.md)|New information about the chat member|
|invite_link|[ChatInviteLink](/bots/api/types/chatinvitelink.md)|*Optional*. Chat invite link, which was used by the user to join the chat; for joining by invite link events only|
|via_join_request|Boolean|*Optional*. *True*, if the user joined the chat after sending a direct join request without using an invite link and being approved by an administrator|
|via_chat_folder_invite_link|Boolean|*Optional*. *True*, if the user joined the chat via a chat folder invite link|

<!-- hew:origin /bots/api/types/chatownerchanged.md -->
# ChatOwnerChanged

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatOwnerChanged](/bots/api#chatownerchanged).

Describes a service message about an ownership change in the chat.

|Field|Type|Description|
|-----------|
|new_owner|[User](/bots/api/types/user.md)|The new owner of the chat|

<!-- hew:origin /bots/api/types/chatownerleft.md -->
# ChatOwnerLeft

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatOwnerLeft](/bots/api#chatownerleft).

Describes a service message about the chat owner leaving the chat.

|Field|Type|Description|
|-----------|
|new_owner|[User](/bots/api/types/user.md)|*Optional*. The user who will become the new owner of the chat if the previous owner does not return to the chat|

<!-- hew:origin /bots/api/types/chatpermissions.md -->
# ChatPermissions

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatPermissions](/bots/api#chatpermissions).

Describes actions that a non-administrator user is allowed to take in a chat.

|Field|Type|Description|
|-----------|
|can_send_messages|Boolean|*Optional*. *True*, if the user is allowed to send text messages, rich messages, contacts, giveaways, giveaway winners, invoices, locations and venues|
|can_send_audios|Boolean|*Optional*. *True*, if the user is allowed to send audios|
|can_send_documents|Boolean|*Optional*. *True*, if the user is allowed to send documents|
|can_send_photos|Boolean|*Optional*. *True*, if the user is allowed to send photos|
|can_send_videos|Boolean|*Optional*. *True*, if the user is allowed to send videos|
|can_send_video_notes|Boolean|*Optional*. *True*, if the user is allowed to send video notes|
|can_send_voice_notes|Boolean|*Optional*. *True*, if the user is allowed to send voice notes|
|can_send_polls|Boolean|*Optional*. *True*, if the user is allowed to send polls and checklists|
|can_send_other_messages|Boolean|*Optional*. *True*, if the user is allowed to send animations, games, stickers, widgets and use inline bots|
|can_add_web_page_previews|Boolean|*Optional*. *True*, if the user is allowed to add web page previews to their messages|
|can_react_to_messages|Boolean|*Optional*. *True*, if the user is allowed to react to messages. If omitted, defaults to the value of *can_send_messages*.|
|can_edit_tag|Boolean|*Optional*. *True*, if the user is allowed to edit their own tag. If omitted, defaults to the value of *can_pin_messages*.|
|can_change_info|Boolean|*Optional*. *True*, if the user is allowed to change the chat title, photo and other settings. Ignored in public supergroups.|
|can_invite_users|Boolean|*Optional*. *True*, if the user is allowed to invite new users to the chat|
|can_pin_messages|Boolean|*Optional*. *True*, if the user is allowed to pin messages. Ignored in public supergroups.|
|can_manage_topics|Boolean|*Optional*. *True*, if the user is allowed to create forum topics. If omitted, defaults to the value of can_pin_messages.|

<!-- hew:origin /bots/api/types/chatphoto.md -->
# ChatPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatPhoto](/bots/api#chatphoto).

This object represents a chat photo.

|Field|Type|Description|
|-----------|
|small_file_id|String|File identifier of small (160x160) chat photo. This file_id can be used only for photo download and only for as long as the photo is not changed.|
|small_file_unique_id|String|Unique file identifier of small (160x160) chat photo, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|big_file_id|String|File identifier of big (640x640) chat photo. This file_id can be used only for photo download and only for as long as the photo is not changed.|
|big_file_unique_id|String|Unique file identifier of big (640x640) chat photo, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|

<!-- hew:origin /bots/api/types/chatshared.md -->
# ChatShared

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatShared](/bots/api#chatshared).

This object contains information about a chat that was shared with the bot using a [KeyboardButtonRequestChat](/bots/api/types/keyboardbuttonrequestchat.md) button.

|Field|Type|Description|
|-----------|
|request_id|Integer|Identifier of the request|
|chat_id|Integer|Identifier of the shared chat. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a 64-bit integer or double-precision float type is safe for storing this identifier. The bot may not have access to the chat and could be unable to use this identifier, unless the chat is already known to the bot by some other means.|
|title|String|*Optional*. Title of the chat, if the title was requested by the bot|
|username|String|*Optional*. Username of the chat, if the username was requested by the bot and available|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|*Optional*. Available sizes of the chat photo, if the photo was requested by the bot|

<!-- hew:origin /bots/api/types/chatsharetheme.md -->
# ChatShareTheme

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatShareTheme](/bots/api#chatsharetheme).

This object describes the theme of the screen for sharing a link to a user or a chat. Currently, it can be one of

* [ChatShareThemeEmoji](/bots/api/types/chatsharethemeemoji.md)
* [ChatShareThemeUniqueGift](/bots/api/types/chatsharethemeuniquegift.md)

<!-- hew:origin /bots/api/types/chatsharethemebackdrop.md -->
# ChatShareThemeBackdrop

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatShareThemeBackdrop](/bots/api#chatsharethemebackdrop).

This object describes a backdrop, which can be used as the background of a theme of the screen for sharing a link to a user or a chat.

|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier of the backdrop|
|name|String|Name of the backdrop|
|colors|[UniqueGiftBackdropColors](/bots/api/types/uniquegiftbackdropcolors.md)|Colors of the backdrop|

<!-- hew:origin /bots/api/types/chatsharethemebackdrops.md -->
# ChatShareThemeBackdrops

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatShareThemeBackdrops](/bots/api#chatsharethemebackdrops).

This object contains a list of backdrops, which can be used as the background of a theme of the screen for sharing a link to a user or a chat.

|Field|Type|Description|
|-----------|
|backdrops|Array of [ChatShareThemeBackdrop](/bots/api/types/chatsharethemebackdrop.md)|The list of backdrops|

<!-- hew:origin /bots/api/types/chatsharethemeemoji.md -->
# ChatShareThemeEmoji

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatShareThemeEmoji](/bots/api#chatsharethemeemoji).

The theme with emoji placed on a background.

|Field|Type|Description|
|-----------|
|type|String|Type of the theme, always "emoji"|
|emojis|Array of [EmojiType](/bots/api/types/emojitype.md)|The emoji; 0-6 regular or custom emoji|
|background_backdrop_id|Integer|*Optional*. Identifier of the backdrop used as the background; omitted if the default background is used. Use [getChatShareThemeBackdrops](/bots/api/methods/getchatsharethemebackdrops.md) to get details about the backdrop.|

<!-- hew:origin /bots/api/types/chatsharethemeuniquegift.md -->
# ChatShareThemeUniqueGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChatShareThemeUniqueGift](/bots/api#chatsharethemeuniquegift).

The theme based on a unique gift owned by the user or the chat.

|Field|Type|Description|
|-----------|
|type|String|Type of the theme, always "unique_gift"|
|gift|[UniqueGift](/bots/api/types/uniquegift.md)|The gift|

<!-- hew:origin /bots/api/types/checklist.md -->
# Checklist

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Checklist](/bots/api#checklist).

Describes a checklist.

|Field|Type|Description|
|-----------|
|title|String|Title of the checklist|
|title_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the checklist title|
|tasks|Array of [ChecklistTask](/bots/api/types/checklisttask.md)|List of tasks in the checklist|
|others_can_add_tasks|True|*Optional*. *True*, if users other than the creator of the list can add tasks to the list|
|others_can_mark_tasks_as_done|True|*Optional*. *True*, if users other than the creator of the list can mark tasks as done or not done|

<!-- hew:origin /bots/api/types/checklisttask.md -->
# ChecklistTask

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChecklistTask](/bots/api#checklisttask).

Describes a task in a checklist.

|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier of the task|
|text|String|Text of the task|
|text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the task text|
|completed_by_user|[User](/bots/api/types/user.md)|*Optional*. User that completed the task; omitted if the task wasn't completed by a user|
|completed_by_chat|[Chat](/bots/api/types/chat.md)|*Optional*. Chat that completed the task; omitted if the task wasn't completed by a chat|
|completion_date|Integer|*Optional*. Point in time (Unix timestamp) when the task was completed; 0 if the task wasn't completed|

<!-- hew:origin /bots/api/types/checklisttasksadded.md -->
# ChecklistTasksAdded

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChecklistTasksAdded](/bots/api#checklisttasksadded).

Describes a service message about tasks added to a checklist.

|Field|Type|Description|
|-----------|
|checklist_message|[Message](/bots/api/types/message.md)|*Optional*. Message containing the checklist to which the tasks were added. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|tasks|Array of [ChecklistTask](/bots/api/types/checklisttask.md)|List of tasks added to the checklist|

<!-- hew:origin /bots/api/types/checklisttasksdone.md -->
# ChecklistTasksDone

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChecklistTasksDone](/bots/api#checklisttasksdone).

Describes a service message about checklist tasks marked as done or not done.

|Field|Type|Description|
|-----------|
|checklist_message|[Message](/bots/api/types/message.md)|*Optional*. Message containing the checklist whose tasks were marked as done or not done. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|marked_as_done_task_ids|Array of Integer|*Optional*. Identifiers of the tasks that were marked as done|
|marked_as_not_done_task_ids|Array of Integer|*Optional*. Identifiers of the tasks that were marked as not done|

<!-- hew:origin /bots/api/types/choseninlineresult.md -->
# ChosenInlineResult

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ChosenInlineResult](/bots/api#choseninlineresult).

Represents a [result](/bots/api/types/inlinequeryresult.md) of an inline query that was chosen by the user and sent to their chat partner.

|Field|Type|Description|
|-----------|
|result_id|String|The unique identifier for the result that was chosen|
|from|[User](/bots/api/types/user.md)|The user that chose the result|
|location|[Location](/bots/api/types/location.md)|*Optional*. Sender location, only for bots that enabled user location requests via [@BotFather](https://t.me/botfather) or using the parameter *needs_inline_query_location* of the method [setMySettings](/bots/api/methods/setmysettings.md)|
|inline_message_id|String|*Optional*. Identifier of the sent inline message. Available only if there is an [inline keyboard](/bots/api/types/inlinekeyboardmarkup.md) attached to the message. Will also be received in [callback queries](/bots/api/types/callbackquery.md) and can be used to [edit](/bots/api.md#updating-messages) the message.|
|query|String|The query that was used to obtain the result|

**Note:** It is necessary to enable [inline feedback](/bots/inline.md#collecting-feedback) via [@BotFather](https://t.me/botfather) or using the parameter *inline_feedback_share_denominator* of the method [setMySettings](/bots/api/methods/setmysettings.md) in order to receive these objects in updates.

<!-- hew:origin /bots/api/types/community.md -->
# Community

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Community](/bots/api#community).

Represents a community (a group of chats).

|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier for this community. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this identifier.|
|name|String|Name of the community|

<!-- hew:origin /bots/api/types/communitychatadded.md -->
# CommunityChatAdded

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [CommunityChatAdded](/bots/api#communitychatadded).

Describes a service message about a chat or a bot being added to a community.

|Field|Type|Description|
|-----------|
|community|[Community](/bots/api/types/community.md)|The new community to which the chat or the bot belongs|

<!-- hew:origin /bots/api/types/communitychatjoined.md -->
# CommunityChatJoined

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [CommunityChatJoined](/bots/api#communitychatjoined).

Describes a service message about a chat being joined by a user from a community.

|Field|Type|Description|
|-----------|
|community|[Community](/bots/api/types/community.md)|The community from which the chat was joined|

<!-- hew:origin /bots/api/types/communitychatremoved.md -->
# CommunityChatRemoved

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [CommunityChatRemoved](/bots/api#communitychatremoved).

Describes a service message about a chat or a bot being removed from a community. Currently holds no information.

<!-- hew:origin /bots/api/types/contact.md -->
# Contact

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Contact](/bots/api#contact).

This object represents a phone contact.

|Field|Type|Description|
|-----------|
|phone_number|String|Contact's phone number|
|first_name|String|Contact's first name|
|last_name|String|*Optional*. Contact's last name|
|user_id|Integer|*Optional*. Contact's user identifier in Telegram. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a 64-bit integer or double-precision float type is safe for storing this identifier.|
|vcard|String|*Optional*. Additional data about the contact in the form of a [vCard](https://en.wikipedia.org/wiki/VCard)|

<!-- hew:origin /bots/api/types/copytextbutton.md -->
# CopyTextButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [CopyTextButton](/bots/api#copytextbutton).

This object represents an inline keyboard button that copies specified text to the clipboard.

|Field|Type|Description|
|-----------|
|text|String|The text to be copied to the clipboard; 1-256 characters|

<!-- hew:origin /bots/api/types/dice.md -->
# Dice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Dice](/bots/api#dice).

This object represents an animated emoji that displays a random value.

|Field|Type|Description|
|-----------|
|emoji|String|Emoji on which the dice throw animation is based|
|value|Integer|Value of the dice, 1-6 for "🎲", "🎯" and "🎳" base emoji, 1-5 for "🏀" and "⚽" base emoji, 1-64 for "🎰" base emoji|

<!-- hew:origin /bots/api/types/directmessagepricechanged.md -->
# DirectMessagePriceChanged

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [DirectMessagePriceChanged](/bots/api#directmessagepricechanged).

Describes a service message about a change in the price of direct messages sent to a channel chat.

|Field|Type|Description|
|-----------|
|are_direct_messages_enabled|Boolean|*True*, if direct messages are enabled for the channel chat; *False* otherwise|
|direct_message_star_count|Integer|*Optional*. The new number of Telegram Stars that must be paid by users for each direct message sent to the channel. Does not apply to users who have been exempted by administrators. Defaults to 0.|

<!-- hew:origin /bots/api/types/directmessagestopic.md -->
# DirectMessagesTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [DirectMessagesTopic](/bots/api#directmessagestopic).

Describes a topic of a direct messages chat.

|Field|Type|Description|
|-----------|
|topic_id|Integer|Unique identifier of the topic. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a 64-bit integer or double-precision float type is safe for storing this identifier.|
|user|[User](/bots/api/types/user.md)|*Optional*. Information about the user that created the topic. Currently, it is always present.|

<!-- hew:origin /bots/api/types/disabledbutton.md -->
# DisabledButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [DisabledButton](/bots/api#disabledbutton).

This object represents a disabled button which does nothing. Currently holds no information.

<!-- hew:origin /bots/api/types/document.md -->
# Document

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Document](/bots/api#document).

This object represents a general file (as opposed to [photos](/bots/api/types/photosize.md), [voice messages](/bots/api/types/voice.md) and [audio files](/bots/api/types/audio.md)).

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|thumbnail|[PhotoSize](/bots/api/types/photosize.md)|*Optional*. Document thumbnail as defined by the sender|
|file_name|String|*Optional*. Original filename as defined by the sender|
|mime_type|String|*Optional*. MIME type of the file as defined by the sender|
|file_size|Integer|*Optional*. File size in bytes. It can be bigger than 2^31 and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this value.|

<!-- hew:origin /bots/api/types/emojitype.md -->
# EmojiType

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [EmojiType](/bots/api#emojitype).

This object describes an emoji. Currently, it can be one of

* [EmojiTypeEmoji](/bots/api/types/emojitypeemoji.md)
* [EmojiTypeCustomEmoji](/bots/api/types/emojitypecustomemoji.md)

<!-- hew:origin /bots/api/types/emojitypecustomemoji.md -->
# EmojiTypeCustomEmoji

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [EmojiTypeCustomEmoji](/bots/api#emojitypecustomemoji).

A custom emoji.

|Field|Type|Description|
|-----------|
|type|String|Type of the emoji, always "custom_emoji"|
|custom_emoji_id|String|Identifier of the custom emoji. Use [getCustomEmojiStickers](/bots/api/methods/getcustomemojistickers.md) to get full information about the sticker.|

<!-- hew:origin /bots/api/types/emojitypeemoji.md -->
# EmojiTypeEmoji

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [EmojiTypeEmoji](/bots/api#emojitypeemoji).

A regular emoji.

|Field|Type|Description|
|-----------|
|type|String|Type of the emoji, always "emoji"|
|emoji|String|The emoji|

<!-- hew:origin /bots/api/types/encryptedcredentials.md -->
# EncryptedCredentials

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [EncryptedCredentials](/bots/api#encryptedcredentials).

Describes data required for decrypting and authenticating [EncryptedPassportElement](/bots/api/types/encryptedpassportelement.md). See the [Telegram Passport Documentation](/passport.md#receiving-information) for a complete description of the data decryption and authentication processes.

|Field|Type|Description|
|-----------|
|data|String|Base64-encoded encrypted JSON-serialized data with unique user's payload, data hashes and secrets required for [EncryptedPassportElement](/bots/api/types/encryptedpassportelement.md) decryption and authentication|
|hash|String|Base64-encoded data hash for data authentication|
|secret|String|Base64-encoded secret, encrypted with the bot's public RSA key, required for data decryption|

<!-- hew:origin /bots/api/types/encryptedpassportelement.md -->
# EncryptedPassportElement

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [EncryptedPassportElement](/bots/api#encryptedpassportelement).

Describes documents or other Telegram Passport elements shared with the bot by the user.

|Field|Type|Description|
|-----------|
|type|String|Element type. One of "personal_details", "passport", "driver_license", "identity_card", "internal_passport", "address", "utility_bill", "bank_statement", "rental_agreement", "passport_registration", "temporary_registration", "phone_number", "email".|
|data|String|*Optional*. Base64-encoded encrypted Telegram Passport element data provided by the user; available only for "personal_details", "passport", "driver_license", "identity_card", "internal_passport" and "address" types. Can be decrypted and verified using the accompanying [EncryptedCredentials](/bots/api/types/encryptedcredentials.md).|
|phone_number|String|*Optional*. User's verified phone number; available only for "phone_number" type|
|email|String|*Optional*. User's verified email address; available only for "email" type|
|files|Array of [PassportFile](/bots/api/types/passportfile.md)|*Optional*. Array of encrypted files with documents provided by the user; available only for "utility_bill", "bank_statement", "rental_agreement", "passport_registration" and "temporary_registration" types. Files can be decrypted and verified using the accompanying [EncryptedCredentials](/bots/api/types/encryptedcredentials.md).|
|front_side|[PassportFile](/bots/api/types/passportfile.md)|*Optional*. Encrypted file with the front side of the document, provided by the user; available only for "passport", "driver_license", "identity_card" and "internal_passport". The file can be decrypted and verified using the accompanying [EncryptedCredentials](/bots/api/types/encryptedcredentials.md).|
|reverse_side|[PassportFile](/bots/api/types/passportfile.md)|*Optional*. Encrypted file with the reverse side of the document, provided by the user; available only for "driver_license" and "identity_card". The file can be decrypted and verified using the accompanying [EncryptedCredentials](/bots/api/types/encryptedcredentials.md).|
|selfie|[PassportFile](/bots/api/types/passportfile.md)|*Optional*. Encrypted file with the selfie of the user holding a document, provided by the user; available if requested for "passport", "driver_license", "identity_card" and "internal_passport". The file can be decrypted and verified using the accompanying [EncryptedCredentials](/bots/api/types/encryptedcredentials.md).|
|translation|Array of [PassportFile](/bots/api/types/passportfile.md)|*Optional*. Array of encrypted files with translated versions of documents provided by the user; available if requested for "passport", "driver_license", "identity_card", "internal_passport", "utility_bill", "bank_statement", "rental_agreement", "passport_registration" and "temporary_registration" types. Files can be decrypted and verified using the accompanying [EncryptedCredentials](/bots/api/types/encryptedcredentials.md).|
|hash|String|Base64-encoded element hash for using in [PassportElementErrorUnspecified](/bots/api/types/passportelementerrorunspecified.md)|

<!-- hew:origin /bots/api/types/ephemeralmessageparameters.md -->
# EphemeralMessageParameters

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [EphemeralMessageParameters](/bots/api#ephemeralmessageparameters).

Describes the parameters of an ephemeral message to be sent.

|Field|Type|Description|
|-----------|
|receiver_user_id|Integer|*Optional*. Identifier of the user who will receive the message; required unless the message is sent as an ephemeral reply to a callback query. If omitted, then the parameter *chat_id* of the method is ignored. If specified together with *callback_query_id*, then it must be the identifier of the user who pressed the button. Must be omitted for messages sent in chats where the bot isn't a member, unless the message is a reply to an ephemeral message. It is not guaranteed that the user will receive the message, especially if they are offline. See [here](/bots/api.md#ephemeral-messages-and-commands) for more details.|
|callback_query_id|String|*Optional*. Identifier of the callback query which triggered the message, if any. If specified and *receiver_user_id* is omitted, then the message is sent as an ephemeral reply to the callback query and will be shown only to the user who pressed the button. Ephemeral replies can't be sent to callback queries from messages in channel direct messages chats. The bot must still answer the callback query using [answerCallbackQuery](/bots/api/methods/answercallbackquery.md).|
|replace_callback_query_message|Boolean|*Optional*. Pass *True* if the ephemeral message must be shown in place of the original message. Must be *False* for callback queries from ephemeral messages, which must be edited using regular *editEphemeralMessage...* methods.|

<!-- hew:origin /bots/api/types/externalreplyinfo.md -->
# ExternalReplyInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ExternalReplyInfo](/bots/api#externalreplyinfo).

This object contains information about a message that is being replied to, which may come from another chat or forum topic.

|Field|Type|Description|
|-----------|
|origin|[MessageOrigin](/bots/api/types/messageorigin.md)|Origin of the message replied to by the given message|
|chat|[Chat](/bots/api/types/chat.md)|*Optional*. Chat the original message belongs to. Available only if the chat is a supergroup or a channel.|
|message_id|Integer|*Optional*. Unique message identifier inside the original chat. Available only if the original chat is a supergroup or a channel.|
|link_preview_options|[LinkPreviewOptions](/bots/api/types/linkpreviewoptions.md)|*Optional*. Options used for link preview generation for the original message, if it is a text message|
|animation|[Animation](/bots/api/types/animation.md)|*Optional*. Message is an animation, information about the animation|
|audio|[Audio](/bots/api/types/audio.md)|*Optional*. Message is an audio file, information about the file|
|document|[Document](/bots/api/types/document.md)|*Optional*. Message is a general file, information about the file|
|live_photo|[LivePhoto](/bots/api/types/livephoto.md)|*Optional*. Message is a live photo, information about the live photo|
|paid_media|[PaidMediaInfo](/bots/api/types/paidmediainfo.md)|*Optional*. Message contains paid media; information about the paid media|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|*Optional*. Message is a photo, available sizes of the photo|
|sticker|[Sticker](/bots/api/types/sticker.md)|*Optional*. Message is a sticker, information about the sticker|
|story|[Story](/bots/api/types/story.md)|*Optional*. Message is a forwarded story|
|video|[Video](/bots/api/types/video.md)|*Optional*. Message is a video, information about the video|
|video_note|[VideoNote](/bots/api/types/videonote.md)|*Optional*. Message is a [video note](https://telegram.org/blog/video-messages-and-telescope), information about the video message|
|voice|[Voice](/bots/api/types/voice.md)|*Optional*. Message is a voice message, information about the file|
|widget|[Widget](/bots/api/types/widget.md)|*Optional*. Message is an HTML widget, information about the widget|
|has_media_spoiler|True|*Optional*. *True*, if the message media is covered by a spoiler animation|
|checklist|[Checklist](/bots/api/types/checklist.md)|*Optional*. Message is a checklist|
|contact|[Contact](/bots/api/types/contact.md)|*Optional*. Message is a shared contact, information about the contact|
|dice|[Dice](/bots/api/types/dice.md)|*Optional*. Message is a dice with random value|
|game|[Game](/bots/api/types/game.md)|*Optional*. Message is a game, information about the game. [More about games »](/bots/api.md#games)|
|giveaway|[Giveaway](/bots/api/types/giveaway.md)|*Optional*. Message is a scheduled giveaway, information about the giveaway|
|giveaway_winners|[GiveawayWinners](/bots/api/types/giveawaywinners.md)|*Optional*. A giveaway with public winners was completed|
|invoice|[Invoice](/bots/api/types/invoice.md)|*Optional*. Message is an invoice for a [payment](/bots/api.md#payments), information about the invoice. [More about payments »](/bots/api.md#payments)|
|location|[Location](/bots/api/types/location.md)|*Optional*. Message is a shared location, information about the location|
|poll|[Poll](/bots/api/types/poll.md)|*Optional*. Message is a native poll, information about the poll|
|venue|[Venue](/bots/api/types/venue.md)|*Optional*. Message is a venue, information about the venue|

<!-- hew:origin /bots/api/types/file.md -->
# File

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [File](/bots/api#file).

This object represents a file ready to be downloaded. The file can be downloaded via the link `https://api.telegram.org/file/bot<token>/<file_path>`. It is guaranteed that the link will be valid for at least 1 hour. When the link expires, a new one can be requested by calling [getFile](/bots/api/methods/getfile.md).

> The maximum file size to download is 20 MB

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|file_size|Integer|*Optional*. File size in bytes. It can be bigger than 2^31 and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this value.|
|file_path|String|*Optional*. File path. Use `https://api.telegram.org/file/bot<token>/<file_path>` to get the file.|

<!-- hew:origin /bots/api/types/forcereply.md -->
# ForceReply

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ForceReply](/bots/api#forcereply).

Upon receiving a message with this object, Telegram clients will display a reply interface to the user (act as if the user has selected the bot's message and tapped 'Reply'). This can be extremely useful if you want to create user-friendly step-by-step interfaces without having to sacrifice [privacy mode](/bots/features.md#privacy-mode). Not supported in channels and for messages sent on behalf of a business account.

|Field|Type|Description|
|-----------|
|force_reply|True|Shows reply interface to the user, as if they had manually selected the bot's message and tapped 'Reply'|
|input_field_placeholder|String|*Optional*. The placeholder to be shown in the input field when the reply is active; 1-64 characters|
|selective|Boolean|*Optional*. Use this parameter if you want to force reply from specific users only. Targets: 1) users that are @mentioned in the *text* of the [Message](/bots/api/types/message.md) object; 2) if the bot's message is a reply to a message in the same chat and forum topic, sender of the original message.|

>**Example:** A [poll bot](https://t.me/PollBot) for groups runs in privacy mode (only receives commands, replies to its messages and mentions). There could be two ways to create a new poll:
>
- Explain to the user how to send a command with parameters (e.g. /newpoll question answer1 answer2). May be appealing for hardcore users but lacks modern-day polish.
- Guide the user through a step-by-step process. 'Please send me your question', 'Cool, now let's add the first answer option', 'Great. Keep adding answer options, then send /done when you're ready'.
>
The last option is definitely more attractive. And if you use [ForceReply](/bots/api/types/forcereply.md) in your bot's questions, it will receive the user's answers even if it only receives replies, commands and mentions - without any extra work for the user.

<!-- hew:origin /bots/api/types/forumtopic.md -->
# ForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ForumTopic](/bots/api#forumtopic).

This object represents a forum topic.

|Field|Type|Description|
|-----------|
|message_thread_id|Integer|Unique identifier of the forum topic|
|name|String|Name of the topic|
|icon_color|Integer|Color of the topic icon in RGB format|
|icon_custom_emoji_id|String|*Optional*. Unique identifier of the custom emoji shown as the topic icon|
|is_name_implicit|True|*Optional*. *True*, if the name of the topic wasn't specified explicitly by its creator and likely needs to be changed by the bot|

<!-- hew:origin /bots/api/types/forumtopicclosed.md -->
# ForumTopicClosed

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ForumTopicClosed](/bots/api#forumtopicclosed).

This object represents a service message about a forum topic closed in the chat. Currently holds no information.

<!-- hew:origin /bots/api/types/forumtopiccreated.md -->
# ForumTopicCreated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ForumTopicCreated](/bots/api#forumtopiccreated).

This object represents a service message about a new forum topic created in the chat.

|Field|Type|Description|
|-----------|
|name|String|Name of the topic|
|icon_color|Integer|Color of the topic icon in RGB format|
|icon_custom_emoji_id|String|*Optional*. Unique identifier of the custom emoji shown as the topic icon|
|is_name_implicit|True|*Optional*. *True*, if the name of the topic wasn't specified explicitly by its creator and likely needs to be changed by the bot|

<!-- hew:origin /bots/api/types/forumtopicedited.md -->
# ForumTopicEdited

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ForumTopicEdited](/bots/api#forumtopicedited).

This object represents a service message about an edited forum topic.

|Field|Type|Description|
|-----------|
|name|String|*Optional*. New name of the topic, if it was edited|
|icon_custom_emoji_id|String|*Optional*. New identifier of the custom emoji shown as the topic icon, if it was edited; an empty string if the icon was removed|

<!-- hew:origin /bots/api/types/forumtopicreopened.md -->
# ForumTopicReopened

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ForumTopicReopened](/bots/api#forumtopicreopened).

This object represents a service message about a forum topic reopened in the chat. Currently holds no information.

<!-- hew:origin /bots/api/types/game.md -->
# Game

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Game](/bots/api#game).

This object represents a game. Use BotFather to create and edit games; their short names will act as unique identifiers.

|Field|Type|Description|
|-----------|
|title|String|Title of the game|
|description|String|Description of the game|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|Photo that will be displayed in the game message in chats|
|text|String|*Optional*. Brief description of the game or high scores included in the game message. Can be automatically edited to include current high scores for the game when the bot calls [setGameScore](/bots/api/methods/setgamescore.md), or manually edited using [editMessageText](/bots/api/methods/editmessagetext.md). 0-4096 characters.|
|text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in *text*, such as usernames, URLs, bot commands, etc.|
|animation|[Animation](/bots/api/types/animation.md)|*Optional*. Animation that will be displayed in the game message in chats. Upload via [BotFather](https://t.me/botfather).|

<!-- hew:origin /bots/api/types/gamehighscore.md -->
# GameHighScore

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [GameHighScore](/bots/api#gamehighscore).

This object represents one row of the high scores table for a game.

|Field|Type|Description|
|-----------|
|position|Integer|Position in high score table for the game|
|user|[User](/bots/api/types/user.md)|User|
|score|Integer|Score|

<!-- hew:origin /bots/api/types/generalforumtopichidden.md -->
# GeneralForumTopicHidden

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [GeneralForumTopicHidden](/bots/api#generalforumtopichidden).

This object represents a service message about the General forum topic hidden in the chat. Currently holds no information.

<!-- hew:origin /bots/api/types/generalforumtopicunhidden.md -->
# GeneralForumTopicUnhidden

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [GeneralForumTopicUnhidden](/bots/api#generalforumtopicunhidden).

This object represents a service message about the General forum topic unhidden in the chat. Currently holds no information.

<!-- hew:origin /bots/api/types/gift.md -->
# Gift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Gift](/bots/api#gift).

This object represents a gift that can be sent by the bot.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier of the gift|
|sticker|[Sticker](/bots/api/types/sticker.md)|The sticker that represents the gift|
|star_count|Integer|The number of Telegram Stars that must be paid to send the sticker|
|upgrade_star_count|Integer|*Optional*. The number of Telegram Stars that must be paid to upgrade the gift to a unique one|
|is_premium|True|*Optional*. *True*, if the gift can only be purchased by Telegram Premium subscribers|
|has_colors|True|*Optional*. *True*, if the gift can be used (after being upgraded) to customize a user's appearance|
|total_count|Integer|*Optional*. The total number of gifts of this type that can be sent by all users; for limited gifts only|
|remaining_count|Integer|*Optional*. The number of remaining gifts of this type that can be sent by all users; for limited gifts only|
|personal_total_count|Integer|*Optional*. The total number of gifts of this type that can be sent by the bot; for limited gifts only|
|personal_remaining_count|Integer|*Optional*. The number of remaining gifts of this type that can be sent by the bot; for limited gifts only|
|background|[GiftBackground](/bots/api/types/giftbackground.md)|*Optional*. Background of the gift|
|unique_gift_variant_count|Integer|*Optional*. The total number of different unique gifts that can be obtained by upgrading the gift|
|publisher_chat|[Chat](/bots/api/types/chat.md)|*Optional*. Information about the chat that published the gift|

<!-- hew:origin /bots/api/types/giftbackground.md -->
# GiftBackground

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [GiftBackground](/bots/api#giftbackground).

This object describes the background of a gift.

|Field|Type|Description|
|-----------|
|center_color|Integer|Center color of the background in RGB format|
|edge_color|Integer|Edge color of the background in RGB format|
|text_color|Integer|Text color of the background in RGB format|

<!-- hew:origin /bots/api/types/giftinfo.md -->
# GiftInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [GiftInfo](/bots/api#giftinfo).

Describes a service message about a regular gift that was sent or received.

|Field|Type|Description|
|-----------|
|gift|[Gift](/bots/api/types/gift.md)|Information about the gift|
|owned_gift_id|String|*Optional*. Unique identifier of the received gift for the bot; only present for gifts received on behalf of business accounts|
|convert_star_count|Integer|*Optional*. Number of Telegram Stars that can be claimed by the receiver by converting the gift; omitted if conversion to Telegram Stars is impossible|
|prepaid_upgrade_star_count|Integer|*Optional*. Number of Telegram Stars that were prepaid for the ability to upgrade the gift|
|is_upgrade_separate|True|*Optional*. *True*, if the gift's upgrade was purchased after the gift was sent|
|can_be_upgraded|True|*Optional*. *True*, if the gift can be upgraded to a unique gift|
|text|String|*Optional*. Text of the message that was added to the gift|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the text|
|is_private|True|*Optional*. *True*, if the sender and gift text are shown only to the gift receiver; otherwise, everyone will be able to see them|
|unique_gift_number|Integer|*Optional*. Unique number reserved for this gift when upgraded. See the *number* field in [UniqueGift](/bots/api/types/uniquegift.md).|

<!-- hew:origin /bots/api/types/gifts.md -->
# Gifts

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Gifts](/bots/api#gifts).

This object represents a list of gifts.

|Field|Type|Description|
|-----------|
|gifts|Array of [Gift](/bots/api/types/gift.md)|The list of gifts|

<!-- hew:origin /bots/api/types/giveaway.md -->
# Giveaway

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Giveaway](/bots/api#giveaway).

This object represents a message about a scheduled giveaway.

|Field|Type|Description|
|-----------|
|chats|Array of [Chat](/bots/api/types/chat.md)|The list of chats which the user must join to participate in the giveaway|
|winners_selection_date|Integer|Point in time (Unix timestamp) when winners of the giveaway will be selected|
|winner_count|Integer|The number of users who are supposed to be selected as winners of the giveaway|
|only_new_members|True|*Optional*. *True*, if only users who join the chats after the giveaway started should be eligible to win|
|has_public_winners|True|*Optional*. *True*, if the list of giveaway winners will be visible to everyone|
|prize_description|String|*Optional*. Description of an additional giveaway prize|
|country_codes|Array of String|*Optional*. A list of two-letter [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country codes indicating the countries from which eligible users for the giveaway must come. If empty, then all users can participate in the giveaway. Users with a phone number that was bought on Fragment can always participate in giveaways.|
|prize_star_count|Integer|*Optional*. The number of Telegram Stars to be split between giveaway winners; for Telegram Star giveaways only|
|premium_subscription_month_count|Integer|*Optional*. The number of months the Telegram Premium subscription won from the giveaway will be active for; for Telegram Premium giveaways only|

<!-- hew:origin /bots/api/types/giveawaycompleted.md -->
# GiveawayCompleted

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [GiveawayCompleted](/bots/api#giveawaycompleted).

This object represents a service message about the completion of a giveaway without public winners.

|Field|Type|Description|
|-----------|
|winner_count|Integer|Number of winners in the giveaway|
|unclaimed_prize_count|Integer|*Optional*. Number of undistributed prizes|
|giveaway_message|[Message](/bots/api/types/message.md)|*Optional*. Message with the giveaway that was completed, if it wasn't deleted|
|is_star_giveaway|True|*Optional*. *True*, if the giveaway is a Telegram Star giveaway. Otherwise, currently, the giveaway is a Telegram Premium giveaway.|

<!-- hew:origin /bots/api/types/giveawaycreated.md -->
# GiveawayCreated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [GiveawayCreated](/bots/api#giveawaycreated).

This object represents a service message about the creation of a scheduled giveaway.

|Field|Type|Description|
|-----------|
|prize_star_count|Integer|*Optional*. The number of Telegram Stars to be split between giveaway winners; for Telegram Star giveaways only|

<!-- hew:origin /bots/api/types/giveawaywinners.md -->
# GiveawayWinners

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [GiveawayWinners](/bots/api#giveawaywinners).

This object represents a message about the completion of a giveaway with public winners.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|The chat that created the giveaway|
|giveaway_message_id|Integer|Identifier of the message with the giveaway in the chat|
|winners_selection_date|Integer|Point in time (Unix timestamp) when winners of the giveaway were selected|
|winner_count|Integer|Total number of winners in the giveaway|
|winners|Array of [User](/bots/api/types/user.md)|List of up to 100 winners of the giveaway|
|additional_chat_count|Integer|*Optional*. The number of other chats the user had to join in order to be eligible for the giveaway|
|prize_star_count|Integer|*Optional*. The number of Telegram Stars that were split between giveaway winners; for Telegram Star giveaways only|
|premium_subscription_month_count|Integer|*Optional*. The number of months the Telegram Premium subscription won from the giveaway will be active for; for Telegram Premium giveaways only|
|unclaimed_prize_count|Integer|*Optional*. Number of undistributed prizes|
|only_new_members|True|*Optional*. *True*, if only users who had joined the chats after the giveaway started were eligible to win|
|was_refunded|True|*Optional*. *True*, if the giveaway was canceled because the payment for it was refunded|
|prize_description|String|*Optional*. Description of an additional giveaway prize|

<!-- hew:origin /bots/api/types/inaccessiblemessage.md -->
# InaccessibleMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InaccessibleMessage](/bots/api#inaccessiblemessage).

This object describes a message that was deleted or is otherwise inaccessible to the bot.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|Chat the message belonged to|
|message_id|Integer|Unique message identifier inside the chat|
|date|Integer|Always 0. The field can be used to differentiate regular and inaccessible messages.|

<!-- hew:origin /bots/api/types/inlinekeyboardbutton.md -->
# InlineKeyboardButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineKeyboardButton](/bots/api#inlinekeyboardbutton).

This object represents one button of an inline keyboard. Exactly one of the fields other than *text*, *icon_custom_emoji_id*, and *style* must be used to specify the type of the button.

|Field|Type|Description|
|-----------|
|text|String|Label text on the button|
|icon_custom_emoji_id|String|*Optional*. Unique identifier of the custom emoji shown before the text of the button. Can only be used by bots that purchased additional usernames on [Fragment](https://fragment.com) or in the messages directly sent by the bot to private, group and supergroup chats if the owner of the bot has a Telegram Premium subscription.|
|style|String|*Optional*. Style of the button. Must be one of "danger" (red), "success" (green) or "primary" (blue). If omitted, then an app-specific style is used.|
|url|String|*Optional*. HTTP or tg:// URL to be opened when the button is pressed. Links `tg://user?id=<user_id>` can be used to mention a user by their identifier without using a username, if this is allowed by their privacy settings.|
|callback_data|String|*Optional*. Data to be sent in a [callback query](/bots/api/types/callbackquery.md) to the bot when the button is pressed, 1-64 bytes|
|web_app|[WebAppInfo](/bots/api/types/webappinfo.md)|*Optional*. Description of the [Web App](/bots/webapps.md) that will be launched when the user presses the button. The Web App will be able to send an arbitrary message on behalf of the user using the method [answerWebAppQuery](/bots/api/methods/answerwebappquery.md). Available only in private chats between a user and the bot. Not supported for messages sent on behalf of a business account and ephemeral messages.|
|login_url|[LoginUrl](/bots/api/types/loginurl.md)|*Optional*. An HTTPS URL used to automatically authorize the user. Can be used as a replacement for the [Telegram Login Widget](/widgets/login.md). Not supported for ephemeral messages.|
|switch_inline_query|String|*Optional*. If set, pressing the button will prompt the user to select one of their chats, open that chat and insert the bot's username and the specified inline query in the input field. May be empty, in which case just the bot's username will be inserted. Not supported for messages sent in channel direct messages chats and on behalf of a business account.|
|switch_inline_query_current_chat|String|*Optional*. If set, pressing the button will insert the bot's username and the specified inline query in the current chat's input field. May be empty, in which case only the bot's username will be inserted.\
\
This offers a quick way for the user to open your bot in inline mode in the same chat - good for selecting something from multiple options. Not supported in channels and for messages sent in channel direct messages chats and on behalf of a business account.|
|switch_inline_query_chosen_chat|[SwitchInlineQueryChosenChat](/bots/api/types/switchinlinequerychosenchat.md)|*Optional*. If set, pressing the button will prompt the user to select one of their chats of the specified type, open that chat and insert the bot's username and the specified inline query in the input field. Not supported for messages sent in channel direct messages chats and on behalf of a business account.|
|copy_text|[CopyTextButton](/bots/api/types/copytextbutton.md)|*Optional*. Description of the button that copies the specified text to the clipboard|
|callback_game|[CallbackGame](/bots/api/types/callbackgame.md)|*Optional*. Description of the game that will be launched when the user presses the button.\
\
**NOTE:** This type of button **must** always be the first button in the first row.|
|pay|Boolean|*Optional*. Specify *True* to send a [Pay button](/bots/api.md#payments). Substrings "⭐" and "XTR" in the button's text will be replaced with a Telegram Star icon. \
\
**NOTE:** This type of button **must** always be the first button in the first row and can only be used in invoice messages.|
|disabled|[DisabledButton](/bots/api/types/disabledbutton.md)|*Optional*. If set, then the button is disabled and does nothing|

<!-- hew:origin /bots/api/types/inlinekeyboardmarkup.md -->
# InlineKeyboardMarkup

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineKeyboardMarkup](/bots/api#inlinekeyboardmarkup).

This object represents an [inline keyboard](/bots/features.md#inline-keyboards) that appears right next to the message it belongs to.

|Field|Type|Description|
|-----------|
|inline_keyboard|Array of Array of [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md)|Array of button rows, each represented by an Array of [InlineKeyboardButton](/bots/api/types/inlinekeyboardbutton.md) objects|
|force_reply|Boolean|*Optional*. Pass *True* if the reply interface must be shown to the user, as if they had manually selected the bot's message and tapped 'Reply'. The value of the field can't be changed when the inline keyboard is edited.|

<!-- hew:origin /bots/api/types/inlinequery.md -->
# InlineQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQuery](/bots/api#inlinequery).

This object represents an incoming inline query. When the user sends an empty query, your bot could return some default or trending results.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier for this query|
|from|[User](/bots/api/types/user.md)|Sender|
|query|String|Text of the query (up to 256 characters)|
|offset|String|Offset of the results to be returned, can be controlled by the bot|
|chat_type|String|*Optional*. Type of the chat from which the inline query was sent. Can be either "sender" for a private chat with the inline query sender, "private", "group", "supergroup", or "channel". The chat type should always be known for requests sent from official clients and most third-party clients, unless the request was sent from a secret chat.|
|location|[Location](/bots/api/types/location.md)|*Optional*. Sender location, only for bots that enabled user location requests via [@BotFather](https://t.me/botfather) or using the parameter *needs_inline_query_location* of the method [setMySettings](/bots/api/methods/setmysettings.md)|

<!-- hew:origin /bots/api/types/inlinequeryresult.md -->
# InlineQueryResult

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResult](/bots/api#inlinequeryresult).

This object represents one result of an inline query. Telegram clients currently support results of the following 20 types:

* [InlineQueryResultCachedAudio](/bots/api/types/inlinequeryresultcachedaudio.md)
* [InlineQueryResultCachedDocument](/bots/api/types/inlinequeryresultcacheddocument.md)
* [InlineQueryResultCachedGif](/bots/api/types/inlinequeryresultcachedgif.md)
* [InlineQueryResultCachedMpeg4Gif](/bots/api/types/inlinequeryresultcachedmpeg4gif.md)
* [InlineQueryResultCachedPhoto](/bots/api/types/inlinequeryresultcachedphoto.md)
* [InlineQueryResultCachedSticker](/bots/api/types/inlinequeryresultcachedsticker.md)
* [InlineQueryResultCachedVideo](/bots/api/types/inlinequeryresultcachedvideo.md)
* [InlineQueryResultCachedVoice](/bots/api/types/inlinequeryresultcachedvoice.md)
* [InlineQueryResultArticle](/bots/api/types/inlinequeryresultarticle.md)
* [InlineQueryResultAudio](/bots/api/types/inlinequeryresultaudio.md)
* [InlineQueryResultContact](/bots/api/types/inlinequeryresultcontact.md)
* [InlineQueryResultGame](/bots/api/types/inlinequeryresultgame.md)
* [InlineQueryResultDocument](/bots/api/types/inlinequeryresultdocument.md)
* [InlineQueryResultGif](/bots/api/types/inlinequeryresultgif.md)
* [InlineQueryResultLocation](/bots/api/types/inlinequeryresultlocation.md)
* [InlineQueryResultMpeg4Gif](/bots/api/types/inlinequeryresultmpeg4gif.md)
* [InlineQueryResultPhoto](/bots/api/types/inlinequeryresultphoto.md)
* [InlineQueryResultVenue](/bots/api/types/inlinequeryresultvenue.md)
* [InlineQueryResultVideo](/bots/api/types/inlinequeryresultvideo.md)
* [InlineQueryResultVoice](/bots/api/types/inlinequeryresultvoice.md)

**Note:** All URLs passed in inline query results will be available to end users and therefore must be assumed to be **public**.

<!-- hew:origin /bots/api/types/inlinequeryresultarticle.md -->
# InlineQueryResultArticle

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultArticle](/bots/api#inlinequeryresultarticle).

Represents a link to an article or web page.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *article*|
|id|String|Unique identifier for this result, 1-64 Bytes|
|title|String|Title of the result|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|Content of the message to be sent|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|url|String|*Optional*. URL of the result|
|description|String|*Optional*. Short description of the result|
|thumbnail_url|String|*Optional*. Url of the thumbnail for the result|
|thumbnail_width|Integer|*Optional*. Thumbnail width|
|thumbnail_height|Integer|*Optional*. Thumbnail height|

<!-- hew:origin /bots/api/types/inlinequeryresultaudio.md -->
# InlineQueryResultAudio

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultAudio](/bots/api#inlinequeryresultaudio).

Represents a link to an MP3 audio file. By default, this audio file will be sent by the user. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the audio.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *audio*|
|id|String|Unique identifier for this result, 1-64 bytes|
|audio_url|String|A valid URL for the audio file|
|title|String|Title|
|caption|String|*Optional*. Caption, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the audio caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|performer|String|*Optional*. Performer|
|audio_duration|Integer|*Optional*. Audio duration in seconds|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the audio|

<!-- hew:origin /bots/api/types/inlinequeryresultcachedaudio.md -->
# InlineQueryResultCachedAudio

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultCachedAudio](/bots/api#inlinequeryresultcachedaudio).

Represents a link to an MP3 audio file stored on the Telegram servers. By default, this audio file will be sent by the user. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the audio.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *audio*|
|id|String|Unique identifier for this result, 1-64 bytes|
|audio_file_id|String|A valid file identifier for the audio file|
|caption|String|*Optional*. Caption, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the audio caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the audio|

<!-- hew:origin /bots/api/types/inlinequeryresultcacheddocument.md -->
# InlineQueryResultCachedDocument

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultCachedDocument](/bots/api#inlinequeryresultcacheddocument).

Represents a link to a file stored on the Telegram servers. By default, this file will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the file.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *document*|
|id|String|Unique identifier for this result, 1-64 bytes|
|title|String|Title for the result|
|document_file_id|String|A valid file identifier for the file|
|description|String|*Optional*. Short description of the result|
|caption|String|*Optional*. Caption of the document to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the document caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the file|

<!-- hew:origin /bots/api/types/inlinequeryresultcachedgif.md -->
# InlineQueryResultCachedGif

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultCachedGif](/bots/api#inlinequeryresultcachedgif).

Represents a link to an animated GIF file stored on the Telegram servers. By default, this animated GIF file will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the animation.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *gif*|
|id|String|Unique identifier for this result, 1-64 bytes|
|gif_file_id|String|A valid file identifier for the GIF file|
|title|String|*Optional*. Title for the result|
|caption|String|*Optional*. Caption of the GIF file to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the GIF animation|

<!-- hew:origin /bots/api/types/inlinequeryresultcachedmpeg4gif.md -->
# InlineQueryResultCachedMpeg4Gif

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultCachedMpeg4Gif](/bots/api#inlinequeryresultcachedmpeg4gif).

Represents a link to a video animation (H.264/MPEG-4 AVC video without sound) stored on the Telegram servers. By default, this animated MPEG-4 file will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the animation.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *mpeg4_gif*|
|id|String|Unique identifier for this result, 1-64 bytes|
|mpeg4_file_id|String|A valid file identifier for the MPEG4 file|
|title|String|*Optional*. Title for the result|
|caption|String|*Optional*. Caption of the MPEG-4 file to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the video animation|

<!-- hew:origin /bots/api/types/inlinequeryresultcachedphoto.md -->
# InlineQueryResultCachedPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultCachedPhoto](/bots/api#inlinequeryresultcachedphoto).

Represents a link to a photo stored on the Telegram servers. By default, this photo will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the photo.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *photo*|
|id|String|Unique identifier for this result, 1-64 bytes|
|photo_file_id|String|A valid file identifier of the photo|
|title|String|*Optional*. Title for the result|
|description|String|*Optional*. Short description of the result|
|caption|String|*Optional*. Caption of the photo to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the photo caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the photo|

<!-- hew:origin /bots/api/types/inlinequeryresultcachedsticker.md -->
# InlineQueryResultCachedSticker

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultCachedSticker](/bots/api#inlinequeryresultcachedsticker).

Represents a link to a sticker stored on the Telegram servers. By default, this sticker will be sent by the user. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the sticker.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *sticker*|
|id|String|Unique identifier for this result, 1-64 bytes|
|sticker_file_id|String|A valid file identifier of the sticker|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the sticker|

<!-- hew:origin /bots/api/types/inlinequeryresultcachedvideo.md -->
# InlineQueryResultCachedVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultCachedVideo](/bots/api#inlinequeryresultcachedvideo).

Represents a link to a video file stored on the Telegram servers. By default, this video file will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the video.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *video*|
|id|String|Unique identifier for this result, 1-64 bytes|
|video_file_id|String|A valid file identifier for the video file|
|title|String|Title for the result|
|description|String|*Optional*. Short description of the result|
|caption|String|*Optional*. Caption of the video to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the video caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the video|

<!-- hew:origin /bots/api/types/inlinequeryresultcachedvoice.md -->
# InlineQueryResultCachedVoice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultCachedVoice](/bots/api#inlinequeryresultcachedvoice).

Represents a link to a voice message stored on the Telegram servers. By default, this voice message will be sent by the user. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the voice message.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *voice*|
|id|String|Unique identifier for this result, 1-64 bytes|
|voice_file_id|String|A valid file identifier for the voice message|
|title|String|Voice message title|
|caption|String|*Optional*. Caption, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the voice message caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the voice message|

<!-- hew:origin /bots/api/types/inlinequeryresultcontact.md -->
# InlineQueryResultContact

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultContact](/bots/api#inlinequeryresultcontact).

Represents a contact with a phone number. By default, this contact will be sent by the user. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the contact.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *contact*|
|id|String|Unique identifier for this result, 1-64 Bytes|
|phone_number|String|Contact's phone number|
|first_name|String|Contact's first name|
|last_name|String|*Optional*. Contact's last name|
|vcard|String|*Optional*. Additional data about the contact in the form of a [vCard](https://en.wikipedia.org/wiki/VCard), 0-2048 bytes|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the contact|
|thumbnail_url|String|*Optional*. Url of the thumbnail for the result|
|thumbnail_width|Integer|*Optional*. Thumbnail width|
|thumbnail_height|Integer|*Optional*. Thumbnail height|

<!-- hew:origin /bots/api/types/inlinequeryresultdocument.md -->
# InlineQueryResultDocument

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultDocument](/bots/api#inlinequeryresultdocument).

Represents a link to a file. By default, this file will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the file. Currently, only **.PDF** and **.ZIP** files can be sent using this method.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *document*|
|id|String|Unique identifier for this result, 1-64 bytes|
|title|String|Title for the result|
|caption|String|*Optional*. Caption of the document to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the document caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|document_url|String|A valid URL for the file|
|mime_type|String|MIME type of the content of the file, either "application/pdf" or "application/zip"|
|description|String|*Optional*. Short description of the result|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the file|
|thumbnail_url|String|*Optional*. URL of the thumbnail (JPEG only) for the file|
|thumbnail_width|Integer|*Optional*. Thumbnail width|
|thumbnail_height|Integer|*Optional*. Thumbnail height|

<!-- hew:origin /bots/api/types/inlinequeryresultgame.md -->
# InlineQueryResultGame

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultGame](/bots/api#inlinequeryresultgame).

Represents a [Game](/bots/api/types/game.md).

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *game*|
|id|String|Unique identifier for this result, 1-64 bytes|
|game_short_name|String|Short name of the game|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|

<!-- hew:origin /bots/api/types/inlinequeryresultgif.md -->
# InlineQueryResultGif

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultGif](/bots/api#inlinequeryresultgif).

Represents a link to an animated GIF file. By default, this animated GIF file will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the animation.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *gif*|
|id|String|Unique identifier for this result, 1-64 bytes|
|gif_url|String|A valid URL for the GIF file|
|gif_width|Integer|*Optional*. Width of the GIF|
|gif_height|Integer|*Optional*. Height of the GIF|
|gif_duration|Integer|*Optional*. Duration of the GIF in seconds|
|thumbnail_url|String|URL of the static (JPEG or GIF) or animated (MPEG4) thumbnail for the result|
|thumbnail_mime_type|String|*Optional*. MIME type of the thumbnail, must be one of "image/jpeg", "image/gif", or "video/mp4". Defaults to "image/jpeg".|
|title|String|*Optional*. Title for the result|
|caption|String|*Optional*. Caption of the GIF file to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the GIF animation|

<!-- hew:origin /bots/api/types/inlinequeryresultlocation.md -->
# InlineQueryResultLocation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultLocation](/bots/api#inlinequeryresultlocation).

Represents a location on a map. By default, the location will be sent by the user. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the location.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *location*|
|id|String|Unique identifier for this result, 1-64 Bytes|
|latitude|Float|Location latitude in degrees|
|longitude|Float|Location longitude in degrees|
|title|String|Location title|
|horizontal_accuracy|Float|*Optional*. The radius of uncertainty for the location, measured in meters; 0-1500|
|live_period|Integer|*Optional*. Period in seconds during which the location can be updated, must be between 60 and 86400, or 0x7FFFFFFF for live locations that can be edited indefinitely|
|heading|Integer|*Optional*. For live locations, a direction in which the user is moving, in degrees. Must be between 1 and 360 if specified.|
|proximity_alert_radius|Integer|*Optional*. For live locations, a maximum distance for proximity alerts about approaching another chat member, in meters. Must be between 1 and 100000 if specified.|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the location|
|thumbnail_url|String|*Optional*. Url of the thumbnail for the result|
|thumbnail_width|Integer|*Optional*. Thumbnail width|
|thumbnail_height|Integer|*Optional*. Thumbnail height|

<!-- hew:origin /bots/api/types/inlinequeryresultmpeg4gif.md -->
# InlineQueryResultMpeg4Gif

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultMpeg4Gif](/bots/api#inlinequeryresultmpeg4gif).

Represents a link to a video animation (H.264/MPEG-4 AVC video without sound). By default, this animated MPEG-4 file will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the animation.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *mpeg4_gif*|
|id|String|Unique identifier for this result, 1-64 bytes|
|mpeg4_url|String|A valid URL for the MPEG4 file|
|mpeg4_width|Integer|*Optional*. Video width|
|mpeg4_height|Integer|*Optional*. Video height|
|mpeg4_duration|Integer|*Optional*. Video duration in seconds|
|thumbnail_url|String|URL of the static (JPEG or GIF) or animated (MPEG4) thumbnail for the result|
|thumbnail_mime_type|String|*Optional*. MIME type of the thumbnail, must be one of "image/jpeg", "image/gif", or "video/mp4". Defaults to "image/jpeg".|
|title|String|*Optional*. Title for the result|
|caption|String|*Optional*. Caption of the MPEG-4 file to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the video animation|

<!-- hew:origin /bots/api/types/inlinequeryresultphoto.md -->
# InlineQueryResultPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultPhoto](/bots/api#inlinequeryresultphoto).

Represents a link to a photo. By default, this photo will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the photo.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *photo*|
|id|String|Unique identifier for this result, 1-64 bytes|
|photo_url|String|A valid URL of the photo. Photo must be in **JPEG** format. Photo size must not exceed 5MB.|
|thumbnail_url|String|URL of the thumbnail for the photo|
|photo_width|Integer|*Optional*. Width of the photo|
|photo_height|Integer|*Optional*. Height of the photo|
|title|String|*Optional*. Title for the result|
|description|String|*Optional*. Short description of the result|
|caption|String|*Optional*. Caption of the photo to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the photo caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the photo|

<!-- hew:origin /bots/api/types/inlinequeryresultsbutton.md -->
# InlineQueryResultsButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultsButton](/bots/api#inlinequeryresultsbutton).

This object represents a button to be shown above inline query results. You **must** use exactly one of the optional fields.

|Field|Type|Description|
|-----------|
|text|String|Label text on the button|
|web_app|[WebAppInfo](/bots/api/types/webappinfo.md)|*Optional*. Description of the [Web App](/bots/webapps.md) that will be launched when the user presses the button. The Web App will be able to switch back to the inline mode using the method [switchInlineQuery](/bots/webapps.md#initializing-mini-apps) inside the Web App.|
|start_parameter|String|*Optional*. [Deep-linking](/bots/features.md#deep-linking) parameter for the /start message sent to the bot when a user presses the button. 1-64 characters, only `A-Z`, `a-z`, `0-9`, `_` and `-` are allowed.\
\
*Example:* An inline bot that sends YouTube videos can ask the user to connect the bot to their YouTube account to adapt search results accordingly. To do this, it displays a 'Connect your YouTube account' button above the results, or even before showing any. The user presses the button, switches to a private chat with the bot and, in doing so, passes a start parameter that instructs the bot to return an OAuth link. Once done, the bot can offer a [*switch_inline*](/bots/api/types/inlinekeyboardmarkup.md) button so that the user can easily return to the chat where they wanted to use the bot's inline capabilities.|

<!-- hew:origin /bots/api/types/inlinequeryresultvenue.md -->
# InlineQueryResultVenue

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultVenue](/bots/api#inlinequeryresultvenue).

Represents a venue. By default, the venue will be sent by the user. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the venue.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *venue*|
|id|String|Unique identifier for this result, 1-64 Bytes|
|latitude|Float|Latitude of the venue location in degrees|
|longitude|Float|Longitude of the venue location in degrees|
|title|String|Title of the venue|
|address|String|Address of the venue|
|foursquare_id|String|*Optional*. Foursquare identifier of the venue if known|
|foursquare_type|String|*Optional*. Foursquare type of the venue, if known. (For example, "arts_entertainment/default", "arts_entertainment/aquarium" or "food/icecream".)|
|google_place_id|String|*Optional*. Google Places identifier of the venue|
|google_place_type|String|*Optional*. Google Places type of the venue. (See [supported types](https://developers.google.com/places/web-service/supported_types).)|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the venue|
|thumbnail_url|String|*Optional*. Url of the thumbnail for the result|
|thumbnail_width|Integer|*Optional*. Thumbnail width|
|thumbnail_height|Integer|*Optional*. Thumbnail height|

<!-- hew:origin /bots/api/types/inlinequeryresultvideo.md -->
# InlineQueryResultVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultVideo](/bots/api#inlinequeryresultvideo).

Represents a link to a page containing an embedded video player or a video file. By default, this video file will be sent by the user with an optional caption. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the video.

> If an InlineQueryResultVideo message contains an embedded video (e.g., YouTube), you **must** replace its content using *input_message_content*.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *video*|
|id|String|Unique identifier for this result, 1-64 bytes|
|video_url|String|A valid URL for the embedded video player or video file|
|mime_type|String|MIME type of the content of the video URL, "text/html" or "video/mp4"|
|thumbnail_url|String|URL of the thumbnail (JPEG only) for the video|
|title|String|Title for the result|
|caption|String|*Optional*. Caption of the video to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the video caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|video_width|Integer|*Optional*. Video width|
|video_height|Integer|*Optional*. Video height|
|video_duration|Integer|*Optional*. Video duration in seconds|
|description|String|*Optional*. Short description of the result|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the video. This field is **required** if InlineQueryResultVideo is used to send an HTML page as a result (e.g., a YouTube video).|

<!-- hew:origin /bots/api/types/inlinequeryresultvoice.md -->
# InlineQueryResultVoice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InlineQueryResultVoice](/bots/api#inlinequeryresultvoice).

Represents a link to a voice recording in an .OGG container encoded with OPUS. By default, this voice recording will be sent by the user. Alternatively, you can use *input_message_content* to send a message with the specified content instead of the voice message.

|Field|Type|Description|
|-----------|
|type|String|Type of the result, must be *voice*|
|id|String|Unique identifier for this result, 1-64 bytes|
|voice_url|String|A valid URL for the voice recording|
|title|String|Recording title|
|caption|String|*Optional*. Caption, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the voice message caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|voice_duration|Integer|*Optional*. Recording duration in seconds|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message|
|input_message_content|[InputMessageContent](/bots/api/types/inputmessagecontent.md)|*Optional*. Content of the message to be sent instead of the voice recording|

<!-- hew:origin /bots/api/types/inputchecklist.md -->
# InputChecklist

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputChecklist](/bots/api#inputchecklist).

Describes a checklist to create.

|Field|Type|Description|
|-----------|
|title|String|Title of the checklist; 1-255 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the title. See [formatting options](/bots/api/formatting.md) for more details.|
|title_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the title, which can be specified instead of parse_mode. Currently, only *bold*, *italic*, *underline*, *strikethrough*, *spoiler*, *custom_emoji*, and *date_time* entities are allowed.|
|tasks|Array of [InputChecklistTask](/bots/api/types/inputchecklisttask.md)|List of 1-30 tasks in the checklist|
|others_can_add_tasks|Boolean|*Optional*. Pass *True* if other users can add tasks to the checklist|
|others_can_mark_tasks_as_done|Boolean|*Optional*. Pass *True* if other users can mark tasks as done or not done in the checklist|

<!-- hew:origin /bots/api/types/inputchecklisttask.md -->
# InputChecklistTask

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputChecklistTask](/bots/api#inputchecklisttask).

Describes a task to add to a checklist.

|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier of the task; must be positive and unique among all task identifiers currently present in the checklist|
|text|String|Text of the task; 1-100 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the text. See [formatting options](/bots/api/formatting.md) for more details.|
|text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the text, which can be specified instead of parse_mode. Currently, only *bold*, *italic*, *underline*, *strikethrough*, *spoiler*, *custom_emoji*, and *date_time* entities are allowed.|

<!-- hew:origin /bots/api/types/inputcontactmessagecontent.md -->
# InputContactMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputContactMessageContent](/bots/api#inputcontactmessagecontent).

Represents the [content](/bots/api/types/inputmessagecontent.md) of a contact message to be sent as the result of an inline query.

|Field|Type|Description|
|-----------|
|phone_number|String|Contact's phone number|
|first_name|String|Contact's first name|
|last_name|String|*Optional*. Contact's last name|
|vcard|String|*Optional*. Additional data about the contact in the form of a [vCard](https://en.wikipedia.org/wiki/VCard), 0-2048 bytes|

<!-- hew:origin /bots/api/types/inputfile.md -->
# InputFile

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputFile](/bots/api#inputfile).

This object represents the contents of a file to be uploaded. Must be posted using multipart/form-data in the usual way that files are uploaded via the browser.

<!-- hew:origin /bots/api/types/inputinvoicemessagecontent.md -->
# InputInvoiceMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputInvoiceMessageContent](/bots/api#inputinvoicemessagecontent).

Represents the [content](/bots/api/types/inputmessagecontent.md) of an invoice message to be sent as the result of an inline query.

|Field|Type|Description|
|-----------|
|title|String|Product name, 1-32 characters|
|description|String|Product description, 1-255 characters|
|payload|String|Bot-defined invoice payload, 1-128 bytes. This will not be displayed to the user; use it for your internal processes.|
|provider_token|String|*Optional*. Payment provider token, obtained via [@BotFather](https://t.me/botfather). Pass an empty string for payments in [Telegram Stars](https://t.me/BotNews/90).|
|currency|String|Three-letter ISO 4217 currency code, see [more on currencies](/bots/payments.md#supported-currencies). Pass "XTR" for payments in [Telegram Stars](https://t.me/BotNews/90).|
|prices|Array of [LabeledPrice](/bots/api/types/labeledprice.md)|Price breakdown, a JSON-serialized list of components (e.g. product price, tax, discount, delivery cost, delivery tax, bonus, etc.). Must contain exactly one item for payments in [Telegram Stars](https://t.me/BotNews/90).|
|max_tip_amount|Integer|*Optional*. The maximum accepted amount for tips in the *smallest units* of the currency (integer, **not** float/double). For example, for a maximum tip of `US$ 1.45` pass `max_tip_amount = 145`. See the *exp* parameter in [currencies.json](/bots/payments/currencies.json); it shows the number of digits past the decimal point for each currency (2 for the majority of currencies). Defaults to 0. Not supported for payments in [Telegram Stars](https://t.me/BotNews/90).|
|suggested_tip_amounts|Array of Integer|*Optional*. A JSON-serialized Array of suggested amounts of tips in the *smallest units* of the currency (integer, **not** float/double). At most 4 suggested tip amounts can be specified. The suggested tip amounts must be positive, passed in a strictly increasing order and must not exceed *max_tip_amount*.|
|provider_data|String|*Optional*. A JSON-serialized object for data about the invoice, which will be shared with the payment provider. A detailed description of the required fields should be provided by the payment provider.|
|photo_url|String|*Optional*. URL of the product photo for the invoice. Can be a photo of the goods or a marketing image for a service.|
|photo_size|Integer|*Optional*. Photo size in bytes|
|photo_width|Integer|*Optional*. Photo width|
|photo_height|Integer|*Optional*. Photo height|
|need_name|Boolean|*Optional*. Pass *True* if you require the user's full name to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_phone_number|Boolean|*Optional*. Pass *True* if you require the user's phone number to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_email|Boolean|*Optional*. Pass *True* if you require the user's email address to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_shipping_address|Boolean|*Optional*. Pass *True* if you require the user's shipping address to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|send_phone_number_to_provider|Boolean|*Optional*. Pass *True* if the user's phone number should be sent to the provider. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|send_email_to_provider|Boolean|*Optional*. Pass *True* if the user's email address should be sent to the provider. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|is_flexible|Boolean|*Optional*. Pass *True* if the final price depends on the shipping method. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|

<!-- hew:origin /bots/api/types/inputlocationmessagecontent.md -->
# InputLocationMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputLocationMessageContent](/bots/api#inputlocationmessagecontent).

Represents the [content](/bots/api/types/inputmessagecontent.md) of a location message to be sent as the result of an inline query.

|Field|Type|Description|
|-----------|
|latitude|Float|Latitude of the location in degrees|
|longitude|Float|Longitude of the location in degrees|
|horizontal_accuracy|Float|*Optional*. The radius of uncertainty for the location, measured in meters; 0-1500|
|live_period|Integer|*Optional*. Period in seconds during which the location can be updated, must be between 60 and 86400, or 0x7FFFFFFF for live locations that can be edited indefinitely|
|heading|Integer|*Optional*. For live locations, a direction in which the user is moving, in degrees. Must be between 1 and 360 if specified.|
|proximity_alert_radius|Integer|*Optional*. For live locations, a maximum distance for proximity alerts about approaching another chat member, in meters. Must be between 1 and 100000 if specified.|

<!-- hew:origin /bots/api/types/inputmedia.md -->
# InputMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMedia](/bots/api#inputmedia).

This object represents the content of a media message to be sent. It should be one of

* [InputMediaAnimation](/bots/api/types/inputmediaanimation.md)
* [InputMediaAudio](/bots/api/types/inputmediaaudio.md)
* [InputMediaDocument](/bots/api/types/inputmediadocument.md)
* [InputMediaLivePhoto](/bots/api/types/inputmedialivephoto.md)
* [InputMediaPhoto](/bots/api/types/inputmediaphoto.md)
* [InputMediaVideo](/bots/api/types/inputmediavideo.md)

<!-- hew:origin /bots/api/types/inputmediaanimation.md -->
# InputMediaAnimation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaAnimation](/bots/api#inputmediaanimation).

Represents an animation file (GIF or H.264/MPEG-4 AVC video without sound) to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *animation*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|thumbnail|String|*Optional*. Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|*Optional*. Caption of the animation to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the animation caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|width|Integer|*Optional*. Animation width|
|height|Integer|*Optional*. Animation height|
|duration|Integer|*Optional*. Animation duration in seconds|
|has_spoiler|Boolean|*Optional*. Pass *True* if the animation needs to be covered with a spoiler animation|

<!-- hew:origin /bots/api/types/inputmediaaudio.md -->
# InputMediaAudio

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaAudio](/bots/api#inputmediaaudio).

Represents an audio file to be treated as music to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *audio*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|thumbnail|String|*Optional*. Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|*Optional*. Caption of the audio to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the audio caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|duration|Integer|*Optional*. Duration of the audio in seconds|
|performer|String|*Optional*. Performer of the audio|
|title|String|*Optional*. Title of the audio|

<!-- hew:origin /bots/api/types/inputmediadocument.md -->
# InputMediaDocument

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaDocument](/bots/api#inputmediadocument).

Represents a general file to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *document*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|thumbnail|String|*Optional*. Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|*Optional*. Caption of the document to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the document caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|disable_content_type_detection|Boolean|*Optional*. Disables automatic server-side content type detection for files uploaded using multipart/form-data. Always *True*, if the document is sent as part of an album.|

<!-- hew:origin /bots/api/types/inputmedialink.md -->
# InputMediaLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaLink](/bots/api#inputmedialink).

Represents an HTTP link to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *link*|
|url|String|HTTP URL of the link|

<!-- hew:origin /bots/api/types/inputmedialivephoto.md -->
# InputMediaLivePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaLivePhoto](/bots/api#inputmedialivephoto).

Represents a live photo to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *live_photo*|
|media|String|Video of the live photo to send. Pass a file_id to send a file that exists on the Telegram servers (recommended) or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files). Sending live photos by a URL is currently unsupported.|
|photo|String|The static photo to send. Pass a file_id to send a file that exists on the Telegram servers (recommended) or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files). Sending live photos by a URL is currently unsupported.|
|caption|String|*Optional*. Caption of the live photo to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the live photo caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|has_spoiler|Boolean|*Optional*. Pass *True* if the live photo needs to be covered with a spoiler animation|

<!-- hew:origin /bots/api/types/inputmedialocation.md -->
# InputMediaLocation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaLocation](/bots/api#inputmedialocation).

Represents a location to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *location*|
|latitude|Float|Latitude of the location|
|longitude|Float|Longitude of the location|
|horizontal_accuracy|Float|*Optional*. The radius of uncertainty for the location, measured in meters; 0-1500|

<!-- hew:origin /bots/api/types/inputmediaphoto.md -->
# InputMediaPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaPhoto](/bots/api#inputmediaphoto).

Represents a photo to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *photo*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|*Optional*. Caption of the photo to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the photo caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|has_spoiler|Boolean|*Optional*. Pass *True* if the photo needs to be covered with a spoiler animation|

<!-- hew:origin /bots/api/types/inputmediasticker.md -->
# InputMediaSticker

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaSticker](/bots/api#inputmediasticker).

Represents a sticker file to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *sticker*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a .WEBP sticker from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new .WEBP, .TGS, or .WEBM sticker using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|emoji|String|*Optional*. Emoji associated with the sticker; only for just uploaded stickers|

<!-- hew:origin /bots/api/types/inputmediavenue.md -->
# InputMediaVenue

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaVenue](/bots/api#inputmediavenue).

Represents a venue to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *venue*|
|latitude|Float|Latitude of the location|
|longitude|Float|Longitude of the location|
|title|String|Name of the venue|
|address|String|Address of the venue|
|foursquare_id|String|*Optional*. Foursquare identifier of the venue|
|foursquare_type|String|*Optional*. Foursquare type of the venue, if known. (For example, "arts_entertainment/default", "arts_entertainment/aquarium" or "food/icecream".)|
|google_place_id|String|*Optional*. Google Places identifier of the venue|
|google_place_type|String|*Optional*. Google Places type of the venue. (See [supported types](https://developers.google.com/places/web-service/supported_types).)|

<!-- hew:origin /bots/api/types/inputmediavideo.md -->
# InputMediaVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaVideo](/bots/api#inputmediavideo).

Represents a video to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *video*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|thumbnail|String|*Optional*. Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|cover|String|*Optional*. Cover for the video in the message. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|start_timestamp|Integer|*Optional*. Start timestamp for the video in the message|
|caption|String|*Optional*. Caption of the video to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the video caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the message media|
|width|Integer|*Optional*. Video width|
|height|Integer|*Optional*. Video height|
|duration|Integer|*Optional*. Video duration in seconds|
|supports_streaming|Boolean|*Optional*. Pass *True* if the uploaded video is suitable for streaming|
|has_spoiler|Boolean|*Optional*. Pass *True* if the video needs to be covered with a spoiler animation|

<!-- hew:origin /bots/api/types/inputmediavoicenote.md -->
# InputMediaVoiceNote

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMediaVoiceNote](/bots/api#inputmediavoicenote).

Represents a voice message file to be sent.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *voice_note*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|*Optional*. Caption of the voice message to be sent, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the voice message caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|duration|Integer|*Optional*. Duration of the voice message in seconds|

<!-- hew:origin /bots/api/types/inputmessagecontent.md -->
# InputMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputMessageContent](/bots/api#inputmessagecontent).

This object represents the content of a message to be sent as a result of an inline query. Telegram clients currently support the following types:

* [InputTextMessageContent](/bots/api/types/inputtextmessagecontent.md)
* [InputRichMessageContent](/bots/api/types/inputrichmessagecontent.md)
* [InputLocationMessageContent](/bots/api/types/inputlocationmessagecontent.md)
* [InputVenueMessageContent](/bots/api/types/inputvenuemessagecontent.md)
* [InputContactMessageContent](/bots/api/types/inputcontactmessagecontent.md)
* [InputInvoiceMessageContent](/bots/api/types/inputinvoicemessagecontent.md)
* [InputWidgetMessageContent](/bots/api/types/inputwidgetmessagecontent.md)
* [InputSharedWidgetMessageContent](/bots/api/types/inputsharedwidgetmessagecontent.md)

<!-- hew:origin /bots/api/types/inputpaidmedia.md -->
# InputPaidMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputPaidMedia](/bots/api#inputpaidmedia).

This object describes the paid media to be sent. Currently, it can be one of

* [InputPaidMediaLivePhoto](/bots/api/types/inputpaidmedialivephoto.md)
* [InputPaidMediaPhoto](/bots/api/types/inputpaidmediaphoto.md)
* [InputPaidMediaVideo](/bots/api/types/inputpaidmediavideo.md)

<!-- hew:origin /bots/api/types/inputpaidmedialivephoto.md -->
# InputPaidMediaLivePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputPaidMediaLivePhoto](/bots/api#inputpaidmedialivephoto).

The paid media to send is a live photo.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *live_photo*|
|media|String|Video of the live photo to send. Pass a file_id to send a file that exists on the Telegram servers (recommended) or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files). Sending live photos by a URL is currently unsupported.|
|photo|String|The static photo to send. Pass a file_id to send a file that exists on the Telegram servers (recommended) or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files). Sending live photos by a URL is currently unsupported.|

<!-- hew:origin /bots/api/types/inputpaidmediaphoto.md -->
# InputPaidMediaPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputPaidMediaPhoto](/bots/api#inputpaidmediaphoto).

The paid media to send is a photo.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *photo*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|

<!-- hew:origin /bots/api/types/inputpaidmediavideo.md -->
# InputPaidMediaVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputPaidMediaVideo](/bots/api#inputpaidmediavideo).

The paid media to send is a video.

|Field|Type|Description|
|-----------|
|type|String|Type of the media, must be *video*|
|media|String|File to send. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|thumbnail|String|*Optional*. Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|cover|String|*Optional*. Cover for the video in the message. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|start_timestamp|Integer|*Optional*. Start timestamp for the video in the message|
|width|Integer|*Optional*. Video width|
|height|Integer|*Optional*. Video height|
|duration|Integer|*Optional*. Video duration in seconds|
|supports_streaming|Boolean|*Optional*. Pass *True* if the uploaded video is suitable for streaming|

<!-- hew:origin /bots/api/types/inputpollmedia.md -->
# InputPollMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputPollMedia](/bots/api#inputpollmedia).

This object represents the content of a poll description or a quiz explanation to be sent. It should be one of

* [InputMediaAnimation](/bots/api/types/inputmediaanimation.md)
* [InputMediaAudio](/bots/api/types/inputmediaaudio.md)
* [InputMediaDocument](/bots/api/types/inputmediadocument.md)
* [InputMediaLivePhoto](/bots/api/types/inputmedialivephoto.md)
* [InputMediaLocation](/bots/api/types/inputmedialocation.md)
* [InputMediaPhoto](/bots/api/types/inputmediaphoto.md)
* [InputMediaVenue](/bots/api/types/inputmediavenue.md)
* [InputMediaVideo](/bots/api/types/inputmediavideo.md)

<!-- hew:origin /bots/api/types/inputpolloption.md -->
# InputPollOption

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputPollOption](/bots/api#inputpolloption).

This object contains information about one answer option in a poll to be sent.

|Field|Type|Description|
|-----------|
|text|String|Option text, 1-100 characters|
|text_parse_mode|String|*Optional*. Mode for parsing entities in the text. See [formatting options](/bots/api/formatting.md) for more details. Currently, only custom emoji entities are allowed.|
|text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. A JSON-serialized list of special entities that appear in the poll option text. It can be specified instead of *text_parse_mode*.|
|media|[InputPollOptionMedia](/bots/api/types/inputpolloptionmedia.md)|*Optional*. Media added to the poll option|

<!-- hew:origin /bots/api/types/inputpolloptionmedia.md -->
# InputPollOptionMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputPollOptionMedia](/bots/api#inputpolloptionmedia).

This object represents the content of a poll option to be sent. It should be one of

* [InputMediaAnimation](/bots/api/types/inputmediaanimation.md)
* [InputMediaLink](/bots/api/types/inputmedialink.md)
* [InputMediaLivePhoto](/bots/api/types/inputmedialivephoto.md)
* [InputMediaLocation](/bots/api/types/inputmedialocation.md)
* [InputMediaPhoto](/bots/api/types/inputmediaphoto.md)
* [InputMediaSticker](/bots/api/types/inputmediasticker.md)
* [InputMediaVenue](/bots/api/types/inputmediavenue.md)
* [InputMediaVideo](/bots/api/types/inputmediavideo.md)

<!-- hew:origin /bots/api/types/inputprofilephoto.md -->
# InputProfilePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputProfilePhoto](/bots/api#inputprofilephoto).

This object describes a profile photo to set. Currently, it can be one of

* [InputProfilePhotoStatic](/bots/api/types/inputprofilephotostatic.md)
* [InputProfilePhotoAnimated](/bots/api/types/inputprofilephotoanimated.md)

<!-- hew:origin /bots/api/types/inputprofilephotoanimated.md -->
# InputProfilePhotoAnimated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputProfilePhotoAnimated](/bots/api#inputprofilephotoanimated).

An animated profile photo in the MPEG4 format.

|Field|Type|Description|
|-----------|
|type|String|Type of the profile photo, must be *animated*|
|animation|String|The animated profile photo. Profile photos can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the photo was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|main_frame_timestamp|Float|*Optional*. Timestamp in seconds of the frame that will be used as the static profile photo. Defaults to 0.0.|

<!-- hew:origin /bots/api/types/inputprofilephotostatic.md -->
# InputProfilePhotoStatic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputProfilePhotoStatic](/bots/api#inputprofilephotostatic).

A static profile photo in the .JPG format.

|Field|Type|Description|
|-----------|
|type|String|Type of the profile photo, must be *static*|
|photo|String|The static profile photo. Profile photos can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the photo was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|

<!-- hew:origin /bots/api/types/inputrichblock.md -->
# InputRichBlock

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlock](/bots/api#inputrichblock).

This object represents a block in a rich formatted message to be sent. Currently, it can be any of the following types:

* [InputRichBlockParagraph](/bots/api/types/inputrichblockparagraph.md)
* [InputRichBlockSectionHeading](/bots/api/types/inputrichblocksectionheading.md)
* [InputRichBlockPreformatted](/bots/api/types/inputrichblockpreformatted.md)
* [InputRichBlockFooter](/bots/api/types/inputrichblockfooter.md)
* [InputRichBlockDivider](/bots/api/types/inputrichblockdivider.md)
* [InputRichBlockMathematicalExpression](/bots/api/types/inputrichblockmathematicalexpression.md)
* [InputRichBlockAnchor](/bots/api/types/inputrichblockanchor.md)
* [InputRichBlockList](/bots/api/types/inputrichblocklist.md)
* [InputRichBlockBlockQuotation](/bots/api/types/inputrichblockblockquotation.md)
* [InputRichBlockExpandableBlockQuotation](/bots/api/types/inputrichblockexpandableblockquotation.md)
* [InputRichBlockPullQuotation](/bots/api/types/inputrichblockpullquotation.md)
* [InputRichBlockCollage](/bots/api/types/inputrichblockcollage.md)
* [InputRichBlockSlideshow](/bots/api/types/inputrichblockslideshow.md)
* [InputRichBlockTable](/bots/api/types/inputrichblocktable.md)
* [InputRichBlockDetails](/bots/api/types/inputrichblockdetails.md)
* [InputRichBlockMap](/bots/api/types/inputrichblockmap.md)
* [InputRichBlockButtons](/bots/api/types/inputrichblockbuttons.md)
* [InputRichBlockAnimation](/bots/api/types/inputrichblockanimation.md)
* [InputRichBlockAudio](/bots/api/types/inputrichblockaudio.md)
* [InputRichBlockDocument](/bots/api/types/inputrichblockdocument.md)
* [InputRichBlockPhoto](/bots/api/types/inputrichblockphoto.md)
* [InputRichBlockVideo](/bots/api/types/inputrichblockvideo.md)
* [InputRichBlockVoiceNote](/bots/api/types/inputrichblockvoicenote.md)
* [InputRichBlockThinking](/bots/api/types/inputrichblockthinking.md)

<!-- hew:origin /bots/api/types/inputrichblockanchor.md -->
# InputRichBlockAnchor

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockAnchor](/bots/api#inputrichblockanchor).

A block with an anchor, corresponding to the HTML tag `<a>` with the attribute `name`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "anchor"|
|name|String|The name of the anchor|

<!-- hew:origin /bots/api/types/inputrichblockanimation.md -->
# InputRichBlockAnimation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockAnimation](/bots/api#inputrichblockanimation).

A block with an animation, corresponding to the HTML tag `<video>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "animation"|
|animation|[InputMediaAnimation](/bots/api/types/inputmediaanimation.md)|The animation. Caption is ignored.|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichblockaudio.md -->
# InputRichBlockAudio

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockAudio](/bots/api#inputrichblockaudio).

A block with a music file, corresponding to the HTML tag `<audio>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "audio"|
|audio|[InputMediaAudio](/bots/api/types/inputmediaaudio.md)|The audio. Caption is ignored.|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichblockblockquotation.md -->
# InputRichBlockBlockQuotation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockBlockQuotation](/bots/api#inputrichblockblockquotation).

A block quotation, corresponding to the HTML tag `<blockquote>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "blockquote"|
|blocks|Array of [InputRichBlock](/bots/api/types/inputrichblock.md)|Content of the block|
|credit|[RichText](/bots/api/types/richtext.md)|*Optional*. Credit of the block|

<!-- hew:origin /bots/api/types/inputrichblockbuttons.md -->
# InputRichBlockButtons

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockButtons](/bots/api#inputrichblockbuttons).

A block containing a list of buttons that are shown in one row, corresponding to the custom HTML tag `<tg-button-row>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "buttons"|
|buttons|Array of [RichMessageButton](/bots/api/types/richmessagebutton.md)|List of 1-8 buttons to send|
|align|String|*Optional*. Horizontal alignment of the buttons. Currently, must be one of "left", "center", or "right".|

<!-- hew:origin /bots/api/types/inputrichblockcollage.md -->
# InputRichBlockCollage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockCollage](/bots/api#inputrichblockcollage).

A collage, corresponding to the custom HTML tag `<tg-collage>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "collage"|
|blocks|Array of [InputRichBlock](/bots/api/types/inputrichblock.md)|Elements of the collage|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichblockdetails.md -->
# InputRichBlockDetails

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockDetails](/bots/api#inputrichblockdetails).

An expandable block for details disclosure, corresponding to the HTML tag `<details>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "details"|
|summary|[RichText](/bots/api/types/richtext.md)|Always shown summary of the block|
|blocks|Array of [InputRichBlock](/bots/api/types/inputrichblock.md)|Content of the block|
|is_open|True|*Optional*. Pass *True* if the content of the block is visible by default|

<!-- hew:origin /bots/api/types/inputrichblockdivider.md -->
# InputRichBlockDivider

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockDivider](/bots/api#inputrichblockdivider).

A divider, corresponding to the HTML tag `<hr/>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "divider"|

<!-- hew:origin /bots/api/types/inputrichblockdocument.md -->
# InputRichBlockDocument

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockDocument](/bots/api#inputrichblockdocument).

A block with a general file, corresponding to the custom HTML tag `<tg-document>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "document"|
|document|[InputMediaDocument](/bots/api/types/inputmediadocument.md)|The document. Caption is ignored.|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichblockexpandableblockquotation.md -->
# InputRichBlockExpandableBlockQuotation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockExpandableBlockQuotation](/bots/api#inputrichblockexpandableblockquotation).

A block quotation, corresponding to the HTML tag `<blockquote>` with the custom attribute `"expandable"`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "expandable_blockquote"|
|blocks|Array of [InputRichBlock](/bots/api/types/inputrichblock.md)|Content of the block|
|credit|[RichText](/bots/api/types/richtext.md)|*Optional*. Credit of the block|

<!-- hew:origin /bots/api/types/inputrichblockfooter.md -->
# InputRichBlockFooter

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockFooter](/bots/api#inputrichblockfooter).

A footer, corresponding to the HTML tag `<footer>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "footer"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|

<!-- hew:origin /bots/api/types/inputrichblocklist.md -->
# InputRichBlockList

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockList](/bots/api#inputrichblocklist).

A list of blocks, corresponding to the HTML tag `<ul>` or `<ol>` with multiple nested tags `<li>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "list"|
|items|Array of [InputRichBlockListItem](/bots/api/types/inputrichblocklistitem.md)|Items of the list|

<!-- hew:origin /bots/api/types/inputrichblocklistitem.md -->
# InputRichBlockListItem

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockListItem](/bots/api#inputrichblocklistitem).

An item of a list to be sent.

|Field|Type|Description|
|-----------|
|blocks|Array of [InputRichBlock](/bots/api/types/inputrichblock.md)|The content of the item|
|has_checkbox|True|*Optional*. Pass *True* if the item has a checkbox|
|is_checked|True|*Optional*. Pass *True* if the item has a checked checkbox|
|value|Integer|*Optional*. For ordered lists, the numeric value of the item label|
|type|String|*Optional*. For ordered lists, the type of the item label; must be one of "a" for lowercase letters, "A" for uppercase letters, "i" for lowercase Roman numerals, "I" for uppercase Roman numerals, or "1" for decimal numbers|

<!-- hew:origin /bots/api/types/inputrichblockmap.md -->
# InputRichBlockMap

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockMap](/bots/api#inputrichblockmap).

A block with a map, corresponding to the custom HTML tag `<tg-map>`. The map's width and height must not exceed 10000 in total. The width and height ratio must be at most 20.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "map"|
|location|[Location](/bots/api/types/location.md)|Location of the center of the map|
|zoom|Integer|*Optional*. Map zoom level; 0-24|
|width|Integer|*Optional*. Map width; 0-10000|
|height|Integer|*Optional*. Map height; 0-10000|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichblockmathematicalexpression.md -->
# InputRichBlockMathematicalExpression

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockMathematicalExpression](/bots/api#inputrichblockmathematicalexpression).

A block with a mathematical expression in LaTeX format, corresponding to the custom HTML tag `<tg-math-block>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "mathematical_expression"|
|expression|String|The mathematical expression in LaTeX format|

<!-- hew:origin /bots/api/types/inputrichblockparagraph.md -->
# InputRichBlockParagraph

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockParagraph](/bots/api#inputrichblockparagraph).

A text paragraph, corresponding to the HTML tag `<p>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "paragraph"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|

<!-- hew:origin /bots/api/types/inputrichblockphoto.md -->
# InputRichBlockPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockPhoto](/bots/api#inputrichblockphoto).

A block with a photo, corresponding to the HTML tag `<img>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "photo"|
|photo|[InputMediaPhoto](/bots/api/types/inputmediaphoto.md)|The photo. Caption is ignored.|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichblockpreformatted.md -->
# InputRichBlockPreformatted

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockPreformatted](/bots/api#inputrichblockpreformatted).

A preformatted text block, corresponding to the nested HTML tags `<pre>` and `<code>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "pre"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|
|language|String|*Optional*. The programming language of the text|

<!-- hew:origin /bots/api/types/inputrichblockpullquotation.md -->
# InputRichBlockPullQuotation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockPullQuotation](/bots/api#inputrichblockpullquotation).

A quotation with centered text, loosely corresponding to the HTML tag `<aside>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "pullquote"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|
|credit|[RichText](/bots/api/types/richtext.md)|*Optional*. Credit of the block|

<!-- hew:origin /bots/api/types/inputrichblocksectionheading.md -->
# InputRichBlockSectionHeading

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockSectionHeading](/bots/api#inputrichblocksectionheading).

A section heading, corresponding to the HTML tags `<h1>`, `<h2>`, `<h3>`, `<h4>`, `<h5>`, or `<h6>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "heading"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|
|size|Integer|Relative size of the text font; 1-6, 1 is the largest, 6 is the smallest|

<!-- hew:origin /bots/api/types/inputrichblockslideshow.md -->
# InputRichBlockSlideshow

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockSlideshow](/bots/api#inputrichblockslideshow).

A slideshow, corresponding to the custom HTML tag `<tg-slideshow>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "slideshow"|
|blocks|Array of [InputRichBlock](/bots/api/types/inputrichblock.md)|Elements of the slideshow|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichblocktable.md -->
# InputRichBlockTable

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockTable](/bots/api#inputrichblocktable).

A table, corresponding to the HTML tag `<table>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "table"|
|cells|Array of Array of [RichBlockTableCell](/bots/api/types/richblocktablecell.md)|Cells of the table|
|is_bordered|True|*Optional*. Pass *True* if the table has borders|
|is_striped|True|*Optional*. Pass *True* if the table is striped|
|is_compact|True|*Optional*. Pass *True* if table cells must have smaller indents|
|caption|[RichText](/bots/api/types/richtext.md)|*Optional*. Caption of the table|

<!-- hew:origin /bots/api/types/inputrichblockthinking.md -->
# InputRichBlockThinking

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockThinking](/bots/api#inputrichblockthinking).

A block with a "Thinking..." placeholder, corresponding to the custom HTML tag `<tg-thinking>`. The block may be used only in [sendRichMessageDraft](/bots/api/methods/sendrichmessagedraft.md); therefore, it can't be received in messages. See [https://t.me/addemoji/AIActions](https://t.me/addemoji/AIActions) for examples of custom emoji that are recommended for usage in the block.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "thinking"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block. See [https://t.me/addemoji/AIActions](https://t.me/addemoji/AIActions) for examples of custom emoji that are recommended for usage in the block.|

<!-- hew:origin /bots/api/types/inputrichblockvideo.md -->
# InputRichBlockVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockVideo](/bots/api#inputrichblockvideo).

A block with a video, corresponding to the HTML tag `<video>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "video"|
|video|[InputMediaVideo](/bots/api/types/inputmediavideo.md)|The video. Caption is ignored.|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichblockvoicenote.md -->
# InputRichBlockVoiceNote

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichBlockVoiceNote](/bots/api#inputrichblockvoicenote).

A block with a voice note, corresponding to the HTML tag `<audio>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "voice_note"|
|voice_note|[InputMediaVoiceNote](/bots/api/types/inputmediavoicenote.md)|The voice note. Caption is ignored.|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/inputrichmessage.md -->
# InputRichMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichMessage](/bots/api#inputrichmessage).

Describes a rich message to be sent. Exactly **one** of the fields *html*, *markdown*, or *blocks* must be used.

|Field|Type|Description|
|-----------|
|blocks|Array of [InputRichBlock](/bots/api/types/inputrichblock.md)|*Optional*. Content of the rich message to send described as a list of blocks|
|html|String|*Optional*. Content of the rich message to send described using HTML formatting. See [rich message formatting options](/bots/api/rich-messages.md#rich-message-formatting-options) for more details. Use the *media* field to specify the media used in the message.|
|markdown|String|*Optional*. Content of the rich message to send described using Markdown formatting. See [rich message formatting options](/bots/api/rich-messages.md#rich-message-formatting-options) for more details. Use the *media* field to specify the media used in the message.|
|media|Array of [InputRichMessageMedia](/bots/api/types/inputrichmessagemedia.md)|*Optional*. List of media that are specified in the *markdown* or *html* fields using `tg://photo?id=`, `tg://video?id=`, `tg://document?id=`, and `tg://audio?id=` links|
|is_rtl|Boolean|*Optional*. Pass *True* if the rich message must be shown right-to-left|
|skip_entity_detection|Boolean|*Optional*. Pass *True* to skip automatic detection of entities (e.g., URLs, email addresses, username mentions, hashtags, cashtags, bot commands, or phone numbers) in the text|

<!-- hew:origin /bots/api/types/inputrichmessagecontent.md -->
# InputRichMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichMessageContent](/bots/api#inputrichmessagecontent).

Represents the [content](/bots/api/types/inputmessagecontent.md) of a rich message to be sent as the result of an inline query.

|Field|Type|Description|
|-----------|
|rich_message|[InputRichMessage](/bots/api/types/inputrichmessage.md)|The message to be sent. Only previously uploaded files may be used in the message.|

<!-- hew:origin /bots/api/types/inputrichmessagemedia.md -->
# InputRichMessageMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputRichMessageMedia](/bots/api#inputrichmessagemedia).

Describes a media element embedded in an outgoing rich message.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier of the media used in a `tg://photo?id=`, `tg://video?id=`, `tg://document?id=`, or `tg://audio?id=` link. 1-64 characters, only `A-Z`, `a-z`, `0-9`, `_` and `-` are allowed.|
|media|[InputMediaAnimation](/bots/api/types/inputmediaanimation.md) or [InputMediaAudio](/bots/api/types/inputmediaaudio.md) or [InputMediaDocument](/bots/api/types/inputmediadocument.md) or [InputMediaPhoto](/bots/api/types/inputmediaphoto.md) or [InputMediaVideo](/bots/api/types/inputmediavideo.md) or [InputMediaVoiceNote](/bots/api/types/inputmediavoicenote.md)|The media to be sent. Everything except the media itself and its properties is ignored.|

<!-- hew:origin /bots/api/types/inputsharedwidgetmessagecontent.md -->
# InputSharedWidgetMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputSharedWidgetMessageContent](/bots/api#inputsharedwidgetmessagecontent).

Represents the [content](/bots/api/types/inputmessagecontent.md) of a message with a shared widget to be sent as the result of an inline query. Currently, widgets can't be sent in response to inline queries in the production environment.

|Field|Type|Description|
|-----------|
|widget_id|String|Unique identifier of the shared widget created by the bot|
|chat_data|String|*Optional*. Data of the widget, which is specific to the message, 0-1024 bytes|
|caption|String|*Optional*. Widget caption, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the widget caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the widget|

<!-- hew:origin /bots/api/types/inputsticker.md -->
# InputSticker

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputSticker](/bots/api#inputsticker).

This object describes a sticker to be added to a sticker set.

|Field|Type|Description|
|-----------|
|sticker|String|The added sticker. Pass a *file_id* as a String to send a file that already exists on the Telegram servers, pass an HTTP URL as a String for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new file using multipart/form-data under &lt;file_attach_name&gt; name. Animated and video stickers can't be uploaded via HTTP URL. [More information on Sending Files »](/bots/api.md#sending-files)|
|format|String|Format of the added sticker, must be one of "static" for a **.WEBP** or **.PNG** image, "animated" for a **.TGS** animation, "video" for a **.WEBM** video|
|emoji_list|Array of String|List of 1-20 emoji associated with the sticker|
|mask_position|[MaskPosition](/bots/api/types/maskposition.md)|*Optional*. Position where the mask should be placed on faces. For "mask" stickers only.|
|keywords|Array of String|*Optional*. List of 0-20 search keywords for the sticker with a total length of up to 64 characters. For "regular" and "custom_emoji" stickers only.|

<!-- hew:origin /bots/api/types/inputstorycontent.md -->
# InputStoryContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputStoryContent](/bots/api#inputstorycontent).

This object describes the content of a story to post. Currently, it can be one of

* [InputStoryContentPhoto](/bots/api/types/inputstorycontentphoto.md)
* [InputStoryContentVideo](/bots/api/types/inputstorycontentvideo.md)

<!-- hew:origin /bots/api/types/inputstorycontentphoto.md -->
# InputStoryContentPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputStoryContentPhoto](/bots/api#inputstorycontentphoto).

Describes a photo to post as a story.

|Field|Type|Description|
|-----------|
|type|String|Type of the content, must be *photo*|
|photo|String|The photo to post as a story. The photo must be of the size 1080x1920 and must not exceed 10 MB. The photo can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the photo was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|

<!-- hew:origin /bots/api/types/inputstorycontentvideo.md -->
# InputStoryContentVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputStoryContentVideo](/bots/api#inputstorycontentvideo).

Describes a video to post as a story.

|Field|Type|Description|
|-----------|
|type|String|Type of the content, must be *video*|
|video|String|The video to post as a story. The video must be of the size 720x1280, streamable, encoded with H.265 codec, with key frames added each second in the MPEG4 format, and must not exceed 30 MB. The video can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the video was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|duration|Float|*Optional*. Precise duration of the video in seconds; 0-60|
|cover_frame_timestamp|Float|*Optional*. Timestamp in seconds of the frame that will be used as the static cover for the story. Defaults to 0.0.|
|is_animation|Boolean|*Optional*. Pass *True* if the video has no sound|

<!-- hew:origin /bots/api/types/inputtextmessagecontent.md -->
# InputTextMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputTextMessageContent](/bots/api#inputtextmessagecontent).

Represents the [content](/bots/api/types/inputmessagecontent.md) of a text message to be sent as the result of an inline query.

|Field|Type|Description|
|-----------|
|message_text|String|Text of the message to be sent, 1-4096 characters|
|parse_mode|String|*Optional*. Mode for parsing entities in the message text. See [formatting options](/bots/api/formatting.md) for more details.|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in message text, which can be specified instead of *parse_mode*|
|link_preview_options|[LinkPreviewOptions](/bots/api/types/linkpreviewoptions.md)|*Optional*. Link preview generation options for the message|

<!-- hew:origin /bots/api/types/inputvenuemessagecontent.md -->
# InputVenueMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputVenueMessageContent](/bots/api#inputvenuemessagecontent).

Represents the [content](/bots/api/types/inputmessagecontent.md) of a venue message to be sent as the result of an inline query.

|Field|Type|Description|
|-----------|
|latitude|Float|Latitude of the venue in degrees|
|longitude|Float|Longitude of the venue in degrees|
|title|String|Name of the venue|
|address|String|Address of the venue|
|foursquare_id|String|*Optional*. Foursquare identifier of the venue, if known|
|foursquare_type|String|*Optional*. Foursquare type of the venue, if known. (For example, "arts_entertainment/default", "arts_entertainment/aquarium" or "food/icecream".)|
|google_place_id|String|*Optional*. Google Places identifier of the venue|
|google_place_type|String|*Optional*. Google Places type of the venue. (See [supported types](https://developers.google.com/places/web-service/supported_types).)|

<!-- hew:origin /bots/api/types/inputwidgetmessagecontent.md -->
# InputWidgetMessageContent

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [InputWidgetMessageContent](/bots/api#inputwidgetmessagecontent).

Represents the [content](/bots/api/types/inputmessagecontent.md) of a message with an [HTML widget](/bots/widgets.md) to be sent as the result of an inline query. Currently, widgets can't be sent in response to inline queries in the production environment.

|Field|Type|Description|
|-----------|
|html|String|HTML code of the widget, 1-32768 bytes. The code must not exceed 4096 bytes when compressed by zlib with the maximum compression level.|
|width|Integer|*Optional*. Width of the widget in logical pixels; omit if the widget must occupy the whole width of the message bubble. The width is clamped by the app to the range from 200 to the maximum width of the message bubble.|
|height|Integer|*Optional*. Height of the widget in logical pixels; omit if the height of the widget isn't fixed. The height is clamped by the app to the range 50-600.|
|public_data|String|*Optional*. Public data of the widget, 0-1024 bytes, which will be available wherever the widget is shown. If the widget is shared, then all messages with it will have the same public data.|
|chat_data|String|*Optional*. Data of the widget, which is specific to the message, 0-1024 bytes|
|caption|String|*Optional*. Widget caption, 0-1024 characters after entities parsing|
|parse_mode|String|*Optional*. Mode for parsing entities in the widget caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. List of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|*Optional*. Pass *True* if the caption must be shown above the widget|
|allow_queries|Boolean|*Optional*. Pass *True* to allow the widget to send queries to the bot|
|is_shared|Boolean|*Optional*. Pass *True* to create a shared widget. Each message sent from the result creates a separate shared widget, whose identifier is received by the bot only in the field *widget_id* of queries from the widget. To send an existing shared widget in response to an inline query, use [InputSharedWidgetMessageContent](/bots/api/types/inputsharedwidgetmessagecontent.md) instead.|

<!-- hew:origin /bots/api/types/invoice.md -->
# Invoice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Invoice](/bots/api#invoice).

This object contains basic information about an invoice.

|Field|Type|Description|
|-----------|
|title|String|Product name|
|description|String|Product description|
|start_parameter|String|Unique bot deep-linking parameter that can be used to generate this invoice|
|currency|String|Three-letter ISO 4217 [currency](/bots/payments.md#supported-currencies) code, or "XTR" for payments in [Telegram Stars](https://t.me/BotNews/90)|
|total_amount|Integer|Total price in the *smallest units* of the currency (integer, **not** float/double). For example, for a price of `US$ 1.45`, `total_amount = 145`. See the *exp* parameter in [currencies.json](/bots/payments/currencies.json); it shows the number of digits past the decimal point for each currency (2 for the majority of currencies).|

<!-- hew:origin /bots/api/types/keyboardbutton.md -->
# KeyboardButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [KeyboardButton](/bots/api#keyboardbutton).

This object represents one button of the reply keyboard. At most one of the fields other than *text*, *icon_custom_emoji_id*, and *style* must be used to specify the type of the button. For simple text buttons, *String* can be used instead of this object to specify the button text.

|Field|Type|Description|
|-----------|
|text|String|Text of the button. If none of the fields other than *text*, *icon_custom_emoji_id*, and *style* are used, it will be sent as a message when the button is pressed.|
|icon_custom_emoji_id|String|*Optional*. Unique identifier of the custom emoji shown before the text of the button. Can only be used by bots that purchased additional usernames on [Fragment](https://fragment.com) or in the messages directly sent by the bot to private, group and supergroup chats if the owner of the bot has a Telegram Premium subscription.|
|style|String|*Optional*. Style of the button. Must be one of "danger" (red), "success" (green) or "primary" (blue). If omitted, then an app-specific style is used.|
|request_users|[KeyboardButtonRequestUsers](/bots/api/types/keyboardbuttonrequestusers.md)|*Optional*. If specified, pressing the button will open a list of suitable users. Identifiers of selected users will be sent to the bot in a "users_shared" service message. Available in private chats only.|
|request_chat|[KeyboardButtonRequestChat](/bots/api/types/keyboardbuttonrequestchat.md)|*Optional*. If specified, pressing the button will open a list of suitable chats. Tapping on a chat will send its identifier to the bot in a "chat_shared" service message. Available in private chats only.|
|request_managed_bot|[KeyboardButtonRequestManagedBot](/bots/api/types/keyboardbuttonrequestmanagedbot.md)|*Optional*. If specified, pressing the button will ask the user to create and share a bot that will be managed by the current bot. Available for bots that enabled management of other bots in the [@BotFather](https://t.me/BotFather) Mini App or using the parameter *can_manage_bots* of the method [setMySettings](/bots/api/methods/setmysettings.md). Available in private chats only.|
|request_contact|Boolean|*Optional*. If *True*, the user's phone number will be sent as a contact when the button is pressed. Available in private chats only.|
|request_location|Boolean|*Optional*. If *True*, the user's current location will be sent when the button is pressed. Available in private chats only.|
|request_poll|[KeyboardButtonPollType](/bots/api/types/keyboardbuttonpolltype.md)|*Optional*. If specified, the user will be asked to create a poll and send it to the bot when the button is pressed. Available in private chats only.|
|web_app|[WebAppInfo](/bots/api/types/webappinfo.md)|*Optional*. If specified, the described [Web App](/bots/webapps.md) will be launched when the button is pressed. The Web App will be able to send a "web_app_data" service message. Available in private chats only.|

<!-- hew:origin /bots/api/types/keyboardbuttonpolltype.md -->
# KeyboardButtonPollType

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [KeyboardButtonPollType](/bots/api#keyboardbuttonpolltype).

This object represents the type of a poll, which is allowed to be created and sent when the corresponding button is pressed.

|Field|Type|Description|
|-----------|
|type|String|*Optional*. If *quiz* is passed, the user will be allowed to create only polls in the quiz mode. If *regular* is passed, only regular polls will be allowed. Otherwise, the user will be allowed to create a poll of any type.|

<!-- hew:origin /bots/api/types/keyboardbuttonrequestchat.md -->
# KeyboardButtonRequestChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [KeyboardButtonRequestChat](/bots/api#keyboardbuttonrequestchat).

This object defines the criteria used to request a suitable chat. Information about the selected chat will be shared with the bot when the corresponding button is pressed. The bot will be granted the requested rights in the chat if appropriate. [More about requesting chats »](/bots/features.md#chat-and-user-selection).

|Field|Type|Description|
|-----------|
|request_id|Integer|Signed 32-bit identifier of the request, which will be received back in the [ChatShared](/bots/api/types/chatshared.md) object. Must be unique within the message.|
|chat_is_channel|Boolean|Pass *True* to request a channel chat, pass *False* to request a group or a supergroup chat|
|chat_is_forum|Boolean|*Optional*. Pass *True* to request a forum supergroup, pass *False* to request a non-forum chat. If not specified, no additional restrictions are applied.|
|chat_has_username|Boolean|*Optional*. Pass *True* to request a supergroup or a channel with a username, pass *False* to request a chat without a username. If not specified, no additional restrictions are applied.|
|chat_is_created|Boolean|*Optional*. Pass *True* to request a chat owned by the user. Otherwise, no additional restrictions are applied.|
|user_administrator_rights|[ChatAdministratorRights](/bots/api/types/chatadministratorrights.md)|*Optional*. A JSON-serialized object listing the required administrator rights of the user in the chat. The rights must be a superset of *bot_administrator_rights*. If not specified, no additional restrictions are applied.|
|bot_administrator_rights|[ChatAdministratorRights](/bots/api/types/chatadministratorrights.md)|*Optional*. A JSON-serialized object listing the required administrator rights of the bot in the chat. The rights must be a subset of *user_administrator_rights*. If not specified, no additional restrictions are applied.|
|bot_is_member|Boolean|*Optional*. Pass *True* to request a chat with the bot as a member. Otherwise, no additional restrictions are applied.|
|request_title|Boolean|*Optional*. Pass *True* to request the chat's title|
|request_username|Boolean|*Optional*. Pass *True* to request the chat's username|
|request_photo|Boolean|*Optional*. Pass *True* to request the chat's photo|

<!-- hew:origin /bots/api/types/keyboardbuttonrequestmanagedbot.md -->
# KeyboardButtonRequestManagedBot

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [KeyboardButtonRequestManagedBot](/bots/api#keyboardbuttonrequestmanagedbot).

This object defines the parameters for the creation of a managed bot. Information about the created bot will be shared with the bot using the update *managed_bot* and a [Message](/bots/api/types/message.md) with the field *managed_bot_created*.

|Field|Type|Description|
|-----------|
|request_id|Integer|Signed 32-bit identifier of the request. Must be unique within the message.|
|suggested_name|String|*Optional*. Suggested name for the bot|
|suggested_username|String|*Optional*. Suggested username for the bot. The username must end with "bot". If the user creating the bot has a Telegram Premium subscription, then the username can also end with "agent", "ai", "app", "game", or "gay"; in this case, the username will be assigned to the bot as a secondary username, and a regular username ending with "bot" will be assigned to the bot automatically.|

<!-- hew:origin /bots/api/types/keyboardbuttonrequestusers.md -->
# KeyboardButtonRequestUsers

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [KeyboardButtonRequestUsers](/bots/api#keyboardbuttonrequestusers).

This object defines the criteria used to request suitable users. Information about the selected users will be shared with the bot when the corresponding button is pressed. [More about requesting users »](/bots/features.md#chat-and-user-selection)

|Field|Type|Description|
|-----------|
|request_id|Integer|Signed 32-bit identifier of the request that will be received back in the [UsersShared](/bots/api/types/usersshared.md) object. Must be unique within the message.|
|user_is_bot|Boolean|*Optional*. Pass *True* to request bots, pass *False* to request regular users. If not specified, no additional restrictions are applied.|
|user_is_premium|Boolean|*Optional*. Pass *True* to request premium users, pass *False* to request non-premium users. If not specified, no additional restrictions are applied.|
|max_quantity|Integer|*Optional*. The maximum number of users to be selected; 1-10. Defaults to 1.|
|request_name|Boolean|*Optional*. Pass *True* to request the users' first and last names|
|request_username|Boolean|*Optional*. Pass *True* to request the users' usernames|
|request_photo|Boolean|*Optional*. Pass *True* to request the users' photos|

<!-- hew:origin /bots/api/types/labeledprice.md -->
# LabeledPrice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [LabeledPrice](/bots/api#labeledprice).

This object represents a portion of the price for goods or services.

|Field|Type|Description|
|-----------|
|label|String|Portion label|
|amount|Integer|Price of the product in the *smallest units* of the [currency](/bots/payments.md#supported-currencies) (integer, **not** float/double). For example, for a price of `US$ 1.45` pass `amount = 145`. See the *exp* parameter in [currencies.json](/bots/payments/currencies.json); it shows the number of digits past the decimal point for each currency (2 for the majority of currencies).|

<!-- hew:origin /bots/api/types/link.md -->
# Link

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Link](/bots/api#link).

Represents an HTTP link.

|Field|Type|Description|
|-----------|
|url|String|URL of the link|

<!-- hew:origin /bots/api/types/linkpreviewoptions.md -->
# LinkPreviewOptions

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [LinkPreviewOptions](/bots/api#linkpreviewoptions).

Describes the options used for link preview generation.

|Field|Type|Description|
|-----------|
|is_disabled|Boolean|*Optional*. *True*, if the link preview is disabled|
|url|String|*Optional*. URL to use for the link preview. If empty, then the first URL found in the message text will be used.|
|prefer_small_media|Boolean|*Optional*. *True*, if the media in the link preview is supposed to be shrunk; ignored if the URL isn't explicitly specified or media size change isn't supported for the preview|
|prefer_large_media|Boolean|*Optional*. *True*, if the media in the link preview is supposed to be enlarged; ignored if the URL isn't explicitly specified or media size change isn't supported for the preview|
|show_above_text|Boolean|*Optional*. *True*, if the link preview must be shown above the message text; otherwise, the link preview will be shown below the message text|

<!-- hew:origin /bots/api/types/livephoto.md -->
# LivePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [LivePhoto](/bots/api#livephoto).

This object represents a live photo.

|Field|Type|Description|
|-----------|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|*Optional*. Available sizes of the corresponding static photo|
|file_id|String|Identifier for the video file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for the video file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|width|Integer|Video width as defined by the sender|
|height|Integer|Video height as defined by the sender|
|duration|Integer|Duration of the video in seconds as defined by the sender|
|mime_type|String|*Optional*. MIME type of the file as defined by the sender|
|file_size|Integer|*Optional*. File size in bytes. It can be bigger than 2^31 and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this value.|

<!-- hew:origin /bots/api/types/location.md -->
# Location

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Location](/bots/api#location).

This object represents a point on the map.

|Field|Type|Description|
|-----------|
|latitude|Float|Latitude as defined by the sender|
|longitude|Float|Longitude as defined by the sender|
|horizontal_accuracy|Float|*Optional*. The radius of uncertainty for the location, measured in meters; 0-1500|
|live_period|Integer|*Optional*. Time relative to the message sending date, during which the location can be updated; in seconds. For active live locations only.|
|heading|Integer|*Optional*. The direction in which the user is moving, in degrees; 1-360. For active live locations only.|
|proximity_alert_radius|Integer|*Optional*. The maximum distance for proximity alerts about approaching another chat member, in meters. For sent live locations only.|

<!-- hew:origin /bots/api/types/locationaddress.md -->
# LocationAddress

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [LocationAddress](/bots/api#locationaddress).

Describes the physical address of a location.

|Field|Type|Description|
|-----------|
|country_code|String|The two-letter ISO 3166-1 alpha-2 country code of the country where the location is located|
|state|String|*Optional*. State of the location|
|city|String|*Optional*. City of the location|
|street|String|*Optional*. Street address of the location|

<!-- hew:origin /bots/api/types/loginurl.md -->
# LoginUrl

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [LoginUrl](/bots/api#loginurl).

This object represents a parameter of the inline keyboard button used to automatically authorize a user. It serves as a great replacement for the [Telegram Login Widget](/widgets/login.md) when the user is coming from Telegram. All the user needs to do is tap/click a button and confirm that they want to log in:

<div class="blog_image_wrap">
  <a href="/file/811140015/1734/8VZFkwWXalM.97872/6127fa62d8a0bf2b3c" target="_blank"><img src="/file/811140909/1631/20k1Z53eiyY.23995/c541e89b74253623d9" title="TITLE" alt="TITLE" srcset="/file/811140015/1734/8VZFkwWXalM.97872/6127fa62d8a0bf2b3c , 2x" /></a>
</div>

> Sample bot: [@DiscussBot](https://t.me/discussbot)

|Field|Type|Description|
|-----------|
|url|String|An HTTPS URL to be opened with user authorization data added to the query string when the button is pressed. If the user refuses to provide authorization data, the original URL without information about the user will be opened. The data added is the same as described in [Receiving authorization data](/widgets/login.md#receiving-authorization-data).\
\
**NOTE:** You **must** always check the hash of the received data to verify the authentication and the integrity of the data as described in [Checking authorization](/widgets/login.md#checking-authorization).|
|forward_text|String|*Optional*. New text of the button in forwarded messages|
|bot_username|String|*Optional*. Username of a bot, which will be used for user authorization; not supported in [RichMessageButton](/bots/api/types/richmessagebutton.md). See [Setting up a bot](/widgets/login.md#setting-up-a-bot) for more details. If not specified, the current bot's username will be assumed. The *url*'s domain must be the same as the domain linked with the bot. See [Linking your domain to the bot](/widgets/login.md#linking-your-domain-to-the-bot) for more details.|
|request_write_access|Boolean|*Optional*. Pass *True* to request the permission for your bot to send messages to the user|

<!-- hew:origin /bots/api/types/managedbotcreated.md -->
# ManagedBotCreated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ManagedBotCreated](/bots/api#managedbotcreated).

This object contains information about the bot that was created to be managed by the current bot.

|Field|Type|Description|
|-----------|
|bot|[User](/bots/api/types/user.md)|Information about the bot. The bot's token can be fetched using the method [getManagedBotToken](/bots/api/methods/getmanagedbottoken.md).|

<!-- hew:origin /bots/api/types/managedbotupdated.md -->
# ManagedBotUpdated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ManagedBotUpdated](/bots/api#managedbotupdated).

This object contains information about the creation, token update, or owner update of a bot that is managed by the current bot.

|Field|Type|Description|
|-----------|
|user|[User](/bots/api/types/user.md)|User that created the bot|
|bot|[User](/bots/api/types/user.md)|Information about the bot. The token of the bot can be fetched using the method [getManagedBotToken](/bots/api/methods/getmanagedbottoken.md).|

<!-- hew:origin /bots/api/types/maskposition.md -->
# MaskPosition

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MaskPosition](/bots/api#maskposition).

This object describes the position on faces where a mask should be placed by default.

|Field|Type|Description|
|-----------|
|point|String|The part of the face relative to which the mask should be placed. One of "forehead", "eyes", "mouth", or "chin".|
|x_shift|Float|Shift by X-axis measured in widths of the mask scaled to the face size, from left to right. For example, choosing -1.0 will place the mask just to the left of the default mask position.|
|y_shift|Float|Shift by Y-axis measured in heights of the mask scaled to the face size, from top to bottom. For example, 1.0 will place the mask just below the default mask position.|
|scale|Float|Mask scaling coefficient. For example, 2.0 means double size.|

<!-- hew:origin /bots/api/types/maybeinaccessiblemessage.md -->
# MaybeInaccessibleMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MaybeInaccessibleMessage](/bots/api#maybeinaccessiblemessage).

This object describes a message that can be inaccessible to the bot. It can be one of

* [Message](/bots/api/types/message.md)
* [InaccessibleMessage](/bots/api/types/inaccessiblemessage.md)

<!-- hew:origin /bots/api/types/menubutton.md -->
# MenuButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MenuButton](/bots/api#menubutton).

This object describes the bot's menu button in a private chat. It should be one of

* [MenuButtonCommands](/bots/api/types/menubuttoncommands.md)
* [MenuButtonWebApp](/bots/api/types/menubuttonwebapp.md)
* [MenuButtonDefault](/bots/api/types/menubuttondefault.md)

If a menu button other than [MenuButtonDefault](/bots/api/types/menubuttondefault.md) is set for a private chat, then it is applied in the chat. Otherwise the default menu button is applied. By default, the menu button opens the list of bot commands.

<!-- hew:origin /bots/api/types/menubuttoncommands.md -->
# MenuButtonCommands

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MenuButtonCommands](/bots/api#menubuttoncommands).

Represents a menu button, which opens the bot's list of commands.

|Field|Type|Description|
|-----------|
|type|String|Type of the button, must be *commands*|

<!-- hew:origin /bots/api/types/menubuttondefault.md -->
# MenuButtonDefault

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MenuButtonDefault](/bots/api#menubuttondefault).

Describes that no specific value for the menu button was set.

|Field|Type|Description|
|-----------|
|type|String|Type of the button, must be *default*|

<!-- hew:origin /bots/api/types/menubuttonwebapp.md -->
# MenuButtonWebApp

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MenuButtonWebApp](/bots/api#menubuttonwebapp).

Represents a menu button, which launches a [Web App](/bots/webapps.md).

|Field|Type|Description|
|-----------|
|type|String|Type of the button, must be *web_app*|
|text|String|Text on the button|
|web_app|[WebAppInfo](/bots/api/types/webappinfo.md)|Description of the Web App that will be launched when the user presses the button. The Web App will be able to send an arbitrary message on behalf of the user using the method [answerWebAppQuery](/bots/api/methods/answerwebappquery.md). Alternatively, a `t.me` link to a Web App of the bot can be specified in the object instead of the Web App's URL, in which case the Web App will be opened as if the user pressed the link.|

<!-- hew:origin /bots/api/types/message.md -->
# Message

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Message](/bots/api#message).

This object represents a message.

|Field|Type|Description|
|-----------|
|message_id|Integer|Unique message identifier inside this chat; 0 for ephemeral messages. In specific instances (e.g., a message containing a video sent to a big chat), the server might automatically schedule a message instead of sending it immediately. In such cases, this field will be 0 and the relevant message will be unusable until it is actually sent.|
|message_thread_id|Integer|*Optional*. Unique identifier of a message thread or forum topic to which the message belongs; for supergroups and private chats only|
|direct_messages_topic|[DirectMessagesTopic](/bots/api/types/directmessagestopic.md)|*Optional*. Information about the direct messages chat topic that contains the message|
|from|[User](/bots/api/types/user.md)|*Optional*. Sender of the message; may be empty for messages sent to channels. For backward compatibility, if the message was sent on behalf of a chat, the field contains a fake sender user in non-channel chats.|
|sender_chat|[Chat](/bots/api/types/chat.md)|*Optional*. Sender of the message when sent on behalf of a chat. For example, the supergroup itself for messages sent by its anonymous administrators or a linked channel for messages automatically forwarded to the channel's discussion group. For backward compatibility, if the message was sent on behalf of a chat, the field *from* contains a fake sender user in non-channel chats.|
|sender_boost_count|Integer|*Optional*. If the sender of the message boosted the chat, the number of boosts added by the user|
|sender_business_bot|[User](/bots/api/types/user.md)|*Optional*. The bot that actually sent the message on behalf of the business account. Available only for outgoing messages sent on behalf of the connected business account.|
|sender_tag|String|*Optional*. Tag or custom title of the sender of the message; for supergroups only|
|receiver_user|[User](/bots/api/types/user.md)|*Optional*. For ephemeral messages, the user who received the message|
|ephemeral_message_id|Integer|*Optional*. For ephemeral messages, identifier of the ephemeral message inside this chat. The identifier may be reused for another ephemeral message after the message is deleted or expires.|
|date|Integer|Date the message was sent in Unix time. It is always a positive number, representing a valid date.|
|guest_query_id|String|*Optional*. The unique identifier for the guest query. Use this identifier with the method [answerGuestQuery](/bots/api/methods/answerguestquery.md) to send a response message. If non-empty, the message belongs to the chat where the guest bot was summoned, which may not coincide with other existing bot chats sharing the same identifier.|
|business_connection_id|String|*Optional*. Unique identifier of the business connection from which the message was received. If non-empty, the message belongs to a chat of the corresponding business account that is independent from any potential bot chat which might share the same identifier.|
|chat|[Chat](/bots/api/types/chat.md)|Chat the message belongs to|
|forward_origin|[MessageOrigin](/bots/api/types/messageorigin.md)|*Optional*. Information about the original message for forwarded messages|
|is_topic_message|True|*Optional*. *True*, if the message is sent to a topic in a forum supergroup or a private chat with the bot|
|is_automatic_forward|True|*Optional*. *True*, if the message is a channel post that was automatically forwarded to the connected discussion group|
|reply_to_message|[Message](/bots/api/types/message.md)|*Optional*. For replies in the same chat and message thread, the original message. Note that the [Message](/bots/api/types/message.md) object in this field will not contain further *reply_to_message* fields even if it itself is a reply. If the message is a reply to an ephemeral message, then this field may be omitted.|
|external_reply|[ExternalReplyInfo](/bots/api/types/externalreplyinfo.md)|*Optional*. Information about the message that is being replied to, which may come from another chat or forum topic|
|quote|[TextQuote](/bots/api/types/textquote.md)|*Optional*. For replies that quote part of the original message, the quoted part of the message|
|reply_to_story|[Story](/bots/api/types/story.md)|*Optional*. For replies to a story, the original story|
|reply_to_checklist_task_id|Integer|*Optional*. Identifier of the specific checklist task that is being replied to|
|reply_to_poll_option_id|String|*Optional*. Persistent identifier of the specific poll option that is being replied to|
|via_bot|[User](/bots/api/types/user.md)|*Optional*. Bot through which the message was sent|
|guest_bot_caller_user|[User](/bots/api/types/user.md)|*Optional*. For a message sent by a guest bot, this is the user whose original message triggered the bot's response|
|guest_bot_caller_chat|[Chat](/bots/api/types/chat.md)|*Optional*. For a message sent by a guest bot, this is the chat whose original message triggered the bot's response|
|edit_date|Integer|*Optional*. Date the message was last edited in Unix time|
|has_protected_content|True|*Optional*. *True*, if the message can't be forwarded|
|is_from_offline|True|*Optional*. *True*, if the message was sent by an implicit action, for example, as an away or a greeting business message, or as a scheduled message|
|is_paid_post|True|*Optional*. *True*, if the message is a paid post. Note that such posts must not be deleted for 24 hours to receive the payment and can't be edited.|
|media_group_id|String|*Optional*. The unique identifier inside this chat of a media message group this message belongs to|
|author_signature|String|*Optional*. Signature of the post author for messages in channels, or the custom title of an anonymous group administrator|
|paid_star_count|Integer|*Optional*. The number of Telegram Stars that were paid by the sender of the message to send it|
|text|String|*Optional*. For text messages, the actual UTF-8 text of the message|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. For text messages, special entities like usernames, URLs, bot commands, etc. that appear in the text|
|link_preview_options|[LinkPreviewOptions](/bots/api/types/linkpreviewoptions.md)|*Optional*. Options used for link preview generation for the message, if it is a text message and link preview options were changed|
|suggested_post_info|[SuggestedPostInfo](/bots/api/types/suggestedpostinfo.md)|*Optional*. Information about suggested post parameters if the message is a suggested post in a channel direct messages chat. If the message is an approved or declined suggested post, then it can't be edited.|
|effect_id|String|*Optional*. Unique identifier of the message effect added to the message|
|rich_message|[RichMessage](/bots/api/types/richmessage.md)|*Optional*. Message is a rich formatted message|
|animation|[Animation](/bots/api/types/animation.md)|*Optional*. Message is an animation, information about the animation. For backward compatibility, when this field is set, the *document* field will also be set.|
|audio|[Audio](/bots/api/types/audio.md)|*Optional*. Message is an audio file, information about the file|
|document|[Document](/bots/api/types/document.md)|*Optional*. Message is a general file, information about the file|
|live_photo|[LivePhoto](/bots/api/types/livephoto.md)|*Optional*. Message is a live photo, information about the live photo. For backward compatibility, when this field is set, the *photo* field will also be set.|
|paid_media|[PaidMediaInfo](/bots/api/types/paidmediainfo.md)|*Optional*. Message contains paid media; information about the paid media|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|*Optional*. Message is a photo, available sizes of the photo|
|sticker|[Sticker](/bots/api/types/sticker.md)|*Optional*. Message is a sticker, information about the sticker|
|story|[Story](/bots/api/types/story.md)|*Optional*. Message is a forwarded story|
|video|[Video](/bots/api/types/video.md)|*Optional*. Message is a video, information about the video|
|video_note|[VideoNote](/bots/api/types/videonote.md)|*Optional*. Message is a [video note](https://telegram.org/blog/video-messages-and-telescope), information about the video message|
|voice|[Voice](/bots/api/types/voice.md)|*Optional*. Message is a voice message, information about the file|
|widget|[Widget](/bots/api/types/widget.md)|*Optional*. Message is an HTML widget, information about the widget|
|caption|String|*Optional*. Caption for the animation, audio, document, live photo, paid media, photo, video, voice, or widget|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. For messages with a caption, special entities like usernames, URLs, bot commands, etc. that appear in the caption|
|show_caption_above_media|True|*Optional*. *True*, if the caption must be shown above the message media or the widget|
|has_media_spoiler|True|*Optional*. *True*, if the message media is covered by a spoiler animation|
|checklist|[Checklist](/bots/api/types/checklist.md)|*Optional*. Message is a checklist|
|contact|[Contact](/bots/api/types/contact.md)|*Optional*. Message is a shared contact, information about the contact|
|dice|[Dice](/bots/api/types/dice.md)|*Optional*. Message is a dice with random value|
|game|[Game](/bots/api/types/game.md)|*Optional*. Message is a game, information about the game. [More about games »](/bots/api.md#games)|
|poll|[Poll](/bots/api/types/poll.md)|*Optional*. Message is a native poll, information about the poll|
|venue|[Venue](/bots/api/types/venue.md)|*Optional*. Message is a venue, information about the venue. For backward compatibility, when this field is set, the *location* field will also be set.|
|location|[Location](/bots/api/types/location.md)|*Optional*. Message is a shared location, information about the location|
|new_chat_members|Array of [User](/bots/api/types/user.md)|*Optional*. New members that were added to the group or supergroup and information about them (the bot itself may be one of these members)|
|left_chat_member|[User](/bots/api/types/user.md)|*Optional*. A member was removed from the group, information about them (this member may be the bot itself)|
|chat_owner_left|[ChatOwnerLeft](/bots/api/types/chatownerleft.md)|*Optional*. Service message: chat owner has left|
|chat_owner_changed|[ChatOwnerChanged](/bots/api/types/chatownerchanged.md)|*Optional*. Service message: chat owner has changed|
|new_chat_title|String|*Optional*. A chat title was changed to this value|
|new_chat_photo|Array of [PhotoSize](/bots/api/types/photosize.md)|*Optional*. A chat photo was changed to this value|
|delete_chat_photo|True|*Optional*. Service message: the chat photo was deleted|
|group_chat_created|True|*Optional*. Service message: the group has been created|
|supergroup_chat_created|True|*Optional*. Service message: the supergroup has been created. This field can't be received in a message coming through updates, because a bot can't be a member of a supergroup when it is created. It can only be found in reply_to_message if someone replies to the very first message in a directly created supergroup.|
|channel_chat_created|True|*Optional*. Service message: the channel has been created. This field can't be received in a message coming through updates, because a bot can't be a member of a channel when it is created. It can only be found in reply_to_message if someone replies to the very first message in a channel.|
|message_auto_delete_timer_changed|[MessageAutoDeleteTimerChanged](/bots/api/types/messageautodeletetimerchanged.md)|*Optional*. Service message: auto-delete timer settings changed in the chat|
|migrate_to_chat_id|Integer|*Optional*. The group has been migrated to a supergroup with the specified identifier. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this identifier.|
|migrate_from_chat_id|Integer|*Optional*. The supergroup has been migrated from a group with the specified identifier. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this identifier.|
|pinned_message|[MaybeInaccessibleMessage](/bots/api/types/maybeinaccessiblemessage.md)|*Optional*. Specified message was pinned. Note that the [Message](/bots/api/types/message.md) object in this field will not contain further *reply_to_message* fields even if it itself is a reply.|
|invoice|[Invoice](/bots/api/types/invoice.md)|*Optional*. Message is an invoice for a [payment](/bots/api.md#payments), information about the invoice. [More about payments »](/bots/api.md#payments)|
|successful_payment|[SuccessfulPayment](/bots/api/types/successfulpayment.md)|*Optional*. Message is a service message about a successful payment, information about the payment. [More about payments »](/bots/api.md#payments)|
|refunded_payment|[RefundedPayment](/bots/api/types/refundedpayment.md)|*Optional*. Message is a service message about a refunded payment, information about the payment. [More about payments »](/bots/api.md#payments)|
|users_shared|[UsersShared](/bots/api/types/usersshared.md)|*Optional*. Service message: users were shared with the bot|
|chat_shared|[ChatShared](/bots/api/types/chatshared.md)|*Optional*. Service message: a chat was shared with the bot|
|gift|[GiftInfo](/bots/api/types/giftinfo.md)|*Optional*. Service message: a regular gift was sent or received|
|unique_gift|[UniqueGiftInfo](/bots/api/types/uniquegiftinfo.md)|*Optional*. Service message: a unique gift was sent or received|
|gift_upgrade_sent|[GiftInfo](/bots/api/types/giftinfo.md)|*Optional*. Service message: upgrade of a gift was purchased after the gift was sent|
|connected_website|String|*Optional*. The domain name of the website on which the user has logged in. [More about Telegram Login »](/widgets/login.md)|
|write_access_allowed|[WriteAccessAllowed](/bots/api/types/writeaccessallowed.md)|*Optional*. Service message: the user allowed the bot to write messages after adding it to the attachment or side menu, launching a Web App from a link, or accepting an explicit request from a Web App sent by the method [requestWriteAccess](/bots/webapps.md#initializing-mini-apps), or the user was invited to the private chat with the bot by the owner of the bot|
|passport_data|[PassportData](/bots/api/types/passportdata.md)|*Optional*. Telegram Passport data|
|proximity_alert_triggered|[ProximityAlertTriggered](/bots/api/types/proximityalerttriggered.md)|*Optional*. Service message: a user in the chat triggered another user's proximity alert while sharing Live Location|
|boost_added|[ChatBoostAdded](/bots/api/types/chatboostadded.md)|*Optional*. Service message: user boosted the chat|
|chat_background_set|[ChatBackground](/bots/api/types/chatbackground.md)|*Optional*. Service message: chat background set|
|checklist_tasks_done|[ChecklistTasksDone](/bots/api/types/checklisttasksdone.md)|*Optional*. Service message: some tasks in a checklist were marked as done or not done|
|checklist_tasks_added|[ChecklistTasksAdded](/bots/api/types/checklisttasksadded.md)|*Optional*. Service message: tasks were added to a checklist|
|community_chat_added|[CommunityChatAdded](/bots/api/types/communitychatadded.md)|*Optional*. Service message: chat or bot added to a [Community](/bots/api/types/community.md)|
|community_chat_joined|[CommunityChatJoined](/bots/api/types/communitychatjoined.md)|*Optional*. Service message: chat was joined by a user from a [Community](/bots/api/types/community.md)|
|community_chat_removed|[CommunityChatRemoved](/bots/api/types/communitychatremoved.md)|*Optional*. Service message: chat or bot removed from a [Community](/bots/api/types/community.md)|
|direct_message_price_changed|[DirectMessagePriceChanged](/bots/api/types/directmessagepricechanged.md)|*Optional*. Service message: the price for paid messages in the corresponding direct messages chat of a channel has changed|
|forum_topic_created|[ForumTopicCreated](/bots/api/types/forumtopiccreated.md)|*Optional*. Service message: forum topic created|
|forum_topic_edited|[ForumTopicEdited](/bots/api/types/forumtopicedited.md)|*Optional*. Service message: forum topic edited|
|forum_topic_closed|[ForumTopicClosed](/bots/api/types/forumtopicclosed.md)|*Optional*. Service message: forum topic closed|
|forum_topic_reopened|[ForumTopicReopened](/bots/api/types/forumtopicreopened.md)|*Optional*. Service message: forum topic reopened|
|general_forum_topic_hidden|[GeneralForumTopicHidden](/bots/api/types/generalforumtopichidden.md)|*Optional*. Service message: the 'General' forum topic hidden|
|general_forum_topic_unhidden|[GeneralForumTopicUnhidden](/bots/api/types/generalforumtopicunhidden.md)|*Optional*. Service message: the 'General' forum topic unhidden|
|giveaway_created|[GiveawayCreated](/bots/api/types/giveawaycreated.md)|*Optional*. Service message: a scheduled giveaway was created|
|giveaway|[Giveaway](/bots/api/types/giveaway.md)|*Optional*. The message is a scheduled giveaway message|
|giveaway_winners|[GiveawayWinners](/bots/api/types/giveawaywinners.md)|*Optional*. A giveaway with public winners was completed|
|giveaway_completed|[GiveawayCompleted](/bots/api/types/giveawaycompleted.md)|*Optional*. Service message: a giveaway without public winners was completed|
|managed_bot_created|[ManagedBotCreated](/bots/api/types/managedbotcreated.md)|*Optional*. Service message: user created a bot that will be managed by the current bot|
|paid_message_price_changed|[PaidMessagePriceChanged](/bots/api/types/paidmessagepricechanged.md)|*Optional*. Service message: the price for paid messages has changed in the chat|
|paid_messages_waived|[PaidMessagesWaived](/bots/api/types/paidmessageswaived.md)|*Optional*. Service message: the sender of the message used a link of the other user, which allows sending messages to the user without paying Telegram Stars|
|poll_option_added|[PollOptionAdded](/bots/api/types/polloptionadded.md)|*Optional*. Service message: answer option was added to a poll|
|poll_option_deleted|[PollOptionDeleted](/bots/api/types/polloptiondeleted.md)|*Optional*. Service message: answer option was deleted from a poll|
|suggested_post_approved|[SuggestedPostApproved](/bots/api/types/suggestedpostapproved.md)|*Optional*. Service message: a suggested post was approved|
|suggested_post_approval_failed|[SuggestedPostApprovalFailed](/bots/api/types/suggestedpostapprovalfailed.md)|*Optional*. Service message: approval of a suggested post has failed|
|suggested_post_declined|[SuggestedPostDeclined](/bots/api/types/suggestedpostdeclined.md)|*Optional*. Service message: a suggested post was declined|
|suggested_post_paid|[SuggestedPostPaid](/bots/api/types/suggestedpostpaid.md)|*Optional*. Service message: payment for a suggested post was received|
|suggested_post_refunded|[SuggestedPostRefunded](/bots/api/types/suggestedpostrefunded.md)|*Optional*. Service message: payment for a suggested post was refunded|
|ton_wallet_transfer|[TonWalletTransfer](/bots/api/types/tonwallettransfer.md)|*Optional*. Service message: a transfer with a TON wallet|
|video_chat_scheduled|[VideoChatScheduled](/bots/api/types/videochatscheduled.md)|*Optional*. Service message: video chat scheduled|
|video_chat_started|[VideoChatStarted](/bots/api/types/videochatstarted.md)|*Optional*. Service message: video chat started|
|video_chat_ended|[VideoChatEnded](/bots/api/types/videochatended.md)|*Optional*. Service message: video chat ended|
|video_chat_participants_invited|[VideoChatParticipantsInvited](/bots/api/types/videochatparticipantsinvited.md)|*Optional*. Service message: new participants invited to a video chat|
|web_app_data|[WebAppData](/bots/api/types/webappdata.md)|*Optional*. Service message: data sent by a Web App|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|*Optional*. [Inline keyboard](/bots/features.md#inline-keyboards) attached to the message. `login_url` buttons are represented as ordinary `url` buttons.|

<!-- hew:origin /bots/api/types/messageautodeletetimerchanged.md -->
# MessageAutoDeleteTimerChanged

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageAutoDeleteTimerChanged](/bots/api#messageautodeletetimerchanged).

This object represents a service message about a change in auto-delete timer settings.

|Field|Type|Description|
|-----------|
|message_auto_delete_time|Integer|New auto-delete time for messages in the chat; in seconds|

<!-- hew:origin /bots/api/types/messageentity.md -->
# MessageEntity

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageEntity](/bots/api#messageentity).

This object represents one special entity in a text message. For example, hashtags, usernames, URLs, etc.

|Field|Type|Description|
|-----------|
|type|String|Type of the entity. Currently, can be "mention" (`@username`), "hashtag" (`#hashtag` or `#hashtag@chatusername`), "cashtag" (`$USD` or `$USD@chatusername`), "bot_command" (`/start@jobs_bot`), "url" (`https://telegram.org`), "email" (`do-not-reply@telegram.org`), "phone_number" (`+1-212-555-0123`), "bank_card_number" (bank card number), "ton_address" (address in the TON blockchain), "bold" (**bold text**), "italic" (*italic text*), "underline" (underlined text), "strikethrough" (strikethrough text), "spoiler" (spoiler message), "blockquote" (block quotation), "expandable_blockquote" (collapsed-by-default block quotation), "code" (monowidth string), "pre" (monowidth block), "text_link" (for clickable text URLs), "text_mention" (for users [without usernames](https://telegram.org/blog/edit#new-mentions)), "custom_emoji" (for inline custom emoji stickers), or "date_time" (for formatted date and time).|
|offset|Integer|Offset in [UTF-16 code units](/api/entities.md#entity-length) to the start of the entity|
|length|Integer|Length of the entity in [UTF-16 code units](/api/entities.md#entity-length)|
|url|String|*Optional*. For "text_link" only, URL that will be opened after the user taps on the text|
|user|[User](/bots/api/types/user.md)|*Optional*. For "text_mention" only, the mentioned user|
|language|String|*Optional*. For "pre" only, the programming language of the entity text|
|custom_emoji_id|String|*Optional*. For "custom_emoji" only, unique identifier of the custom emoji. Use [getCustomEmojiStickers](/bots/api/methods/getcustomemojistickers.md) to get full information about the sticker.|
|unix_time|Integer|*Optional*. For "date_time" only, the Unix time associated with the entity|
|date_time_format|String|*Optional*. For "date_time" only, the string that defines the formatting of the date and time. See [date-time entity formatting](/bots/api/formatting.md#date-time-entity-formatting) for more details.|

<!-- hew:origin /bots/api/types/messagegenerationstopped.md -->
# MessageGenerationStopped

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageGenerationStopped](/bots/api#messagegenerationstopped).

This object describes an update about a user stopping message generation.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|Chat in which the message is generated|
|message_thread_id|Integer|*Optional*. Unique identifier of the message thread in which the message is generated|
|draft_id|Integer|Unique identifier of the message draft which was stopped|

<!-- hew:origin /bots/api/types/messageid.md -->
# MessageId

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageId](/bots/api#messageid).

This object represents a unique message identifier.

|Field|Type|Description|
|-----------|
|message_id|Integer|Unique message identifier. In specific instances (e.g., a message containing a video sent to a big chat), the server might automatically schedule a message instead of sending it immediately. In such cases, this field will be 0 and the relevant message will be unusable until it is actually sent.|

<!-- hew:origin /bots/api/types/messageorigin.md -->
# MessageOrigin

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageOrigin](/bots/api#messageorigin).

This object describes the origin of a message. It can be one of

* [MessageOriginUser](/bots/api/types/messageoriginuser.md)
* [MessageOriginHiddenUser](/bots/api/types/messageoriginhiddenuser.md)
* [MessageOriginChat](/bots/api/types/messageoriginchat.md)
* [MessageOriginChannel](/bots/api/types/messageoriginchannel.md)

<!-- hew:origin /bots/api/types/messageoriginchannel.md -->
# MessageOriginChannel

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageOriginChannel](/bots/api#messageoriginchannel).

The message was originally sent to a channel chat.

|Field|Type|Description|
|-----------|
|type|String|Type of the message origin, always "channel"|
|date|Integer|Date the message was sent originally in Unix time|
|chat|[Chat](/bots/api/types/chat.md)|Channel chat to which the message was originally sent|
|message_id|Integer|Unique message identifier inside the chat|
|author_signature|String|*Optional*. Signature of the original post author|

<!-- hew:origin /bots/api/types/messageoriginchat.md -->
# MessageOriginChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageOriginChat](/bots/api#messageoriginchat).

The message was originally sent on behalf of a chat to a group chat.

|Field|Type|Description|
|-----------|
|type|String|Type of the message origin, always "chat"|
|date|Integer|Date the message was sent originally in Unix time|
|sender_chat|[Chat](/bots/api/types/chat.md)|Chat that sent the message originally|
|author_signature|String|*Optional*. For messages originally sent by an anonymous chat administrator, original message author signature|

<!-- hew:origin /bots/api/types/messageoriginhiddenuser.md -->
# MessageOriginHiddenUser

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageOriginHiddenUser](/bots/api#messageoriginhiddenuser).

The message was originally sent by an unknown user.

|Field|Type|Description|
|-----------|
|type|String|Type of the message origin, always "hidden_user"|
|date|Integer|Date the message was sent originally in Unix time|
|sender_user_name|String|Name of the user that sent the message originally|

<!-- hew:origin /bots/api/types/messageoriginuser.md -->
# MessageOriginUser

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageOriginUser](/bots/api#messageoriginuser).

The message was originally sent by a known user.

|Field|Type|Description|
|-----------|
|type|String|Type of the message origin, always "user"|
|date|Integer|Date the message was sent originally in Unix time|
|sender_user|[User](/bots/api/types/user.md)|User that sent the message originally|

<!-- hew:origin /bots/api/types/messagereactioncountupdated.md -->
# MessageReactionCountUpdated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageReactionCountUpdated](/bots/api#messagereactioncountupdated).

This object represents reaction changes on a message with anonymous reactions.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|The chat containing the message|
|message_id|Integer|Unique message identifier inside the chat|
|date|Integer|Date of the change in Unix time|
|reactions|Array of [ReactionCount](/bots/api/types/reactioncount.md)|List of reactions that are present on the message|

<!-- hew:origin /bots/api/types/messagereactionupdated.md -->
# MessageReactionUpdated

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [MessageReactionUpdated](/bots/api#messagereactionupdated).

This object represents a change of a reaction on a message performed by a user.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|The chat containing the message the user reacted to|
|message_id|Integer|Unique identifier of the message inside the chat|
|user|[User](/bots/api/types/user.md)|*Optional*. The user that changed the reaction, if the user isn't anonymous|
|actor_chat|[Chat](/bots/api/types/chat.md)|*Optional*. The chat on behalf of which the reaction was changed, if the user is anonymous|
|date|Integer|Date of the change in Unix time|
|old_reaction|Array of [ReactionType](/bots/api/types/reactiontype.md)|Previous list of reaction types that were set by the user|
|new_reaction|Array of [ReactionType](/bots/api/types/reactiontype.md)|New list of reaction types that have been set by the user|

<!-- hew:origin /bots/api/types/orderinfo.md -->
# OrderInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [OrderInfo](/bots/api#orderinfo).

This object represents information about an order.

|Field|Type|Description|
|-----------|
|name|String|*Optional*. User name|
|phone_number|String|*Optional*. User's phone number|
|email|String|*Optional*. User email|
|shipping_address|[ShippingAddress](/bots/api/types/shippingaddress.md)|*Optional*. User shipping address|

<!-- hew:origin /bots/api/types/ownedgift.md -->
# OwnedGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [OwnedGift](/bots/api#ownedgift).

This object describes a gift received and owned by a user or a chat. Currently, it can be one of

* [OwnedGiftRegular](/bots/api/types/ownedgiftregular.md)
* [OwnedGiftUnique](/bots/api/types/ownedgiftunique.md)

<!-- hew:origin /bots/api/types/ownedgiftregular.md -->
# OwnedGiftRegular

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [OwnedGiftRegular](/bots/api#ownedgiftregular).

Describes a regular gift owned by a user or a chat.

|Field|Type|Description|
|-----------|
|type|String|Type of the gift, always "regular"|
|gift|[Gift](/bots/api/types/gift.md)|Information about the regular gift|
|owned_gift_id|String|*Optional*. Unique identifier of the gift for the bot; for gifts received on behalf of business accounts only|
|sender_user|[User](/bots/api/types/user.md)|*Optional*. Sender of the gift if it is a known user|
|send_date|Integer|Date the gift was sent in Unix time|
|text|String|*Optional*. Text of the message that was added to the gift|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the text|
|is_private|True|*Optional*. *True*, if the sender and gift text are shown only to the gift receiver; otherwise, everyone will be able to see them|
|is_saved|True|*Optional*. *True*, if the gift is displayed on the account's profile page; for gifts received on behalf of business accounts only|
|can_be_upgraded|True|*Optional*. *True*, if the gift can be upgraded to a unique gift; for gifts received on behalf of business accounts only|
|was_refunded|True|*Optional*. *True*, if the gift was refunded and isn't available anymore|
|convert_star_count|Integer|*Optional*. Number of Telegram Stars that can be claimed by the receiver instead of the gift; omitted if the gift cannot be converted to Telegram Stars; for gifts received on behalf of business accounts only|
|prepaid_upgrade_star_count|Integer|*Optional*. Number of Telegram Stars that were paid for the ability to upgrade the gift|
|is_upgrade_separate|True|*Optional*. *True*, if the gift's upgrade was purchased after the gift was sent; for gifts received on behalf of business accounts only|
|unique_gift_number|Integer|*Optional*. Unique number reserved for this gift when upgraded. See the *number* field in [UniqueGift](/bots/api/types/uniquegift.md).|

<!-- hew:origin /bots/api/types/ownedgifts.md -->
# OwnedGifts

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [OwnedGifts](/bots/api#ownedgifts).

Contains the list of gifts received and owned by a user or a chat.

|Field|Type|Description|
|-----------|
|total_count|Integer|The total number of gifts owned by the user or the chat|
|gifts|Array of [OwnedGift](/bots/api/types/ownedgift.md)|The list of gifts|
|next_offset|String|*Optional*. Offset for the next request. If empty, then there are no more results.|

<!-- hew:origin /bots/api/types/ownedgiftunique.md -->
# OwnedGiftUnique

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [OwnedGiftUnique](/bots/api#ownedgiftunique).

Describes a unique gift received and owned by a user or a chat.

|Field|Type|Description|
|-----------|
|type|String|Type of the gift, always "unique"|
|gift|[UniqueGift](/bots/api/types/uniquegift.md)|Information about the unique gift|
|owned_gift_id|String|*Optional*. Unique identifier of the received gift for the bot; for gifts received on behalf of business accounts only|
|sender_user|[User](/bots/api/types/user.md)|*Optional*. Sender of the gift if it is a known user|
|send_date|Integer|Date the gift was sent in Unix time|
|is_saved|True|*Optional*. *True*, if the gift is displayed on the account's profile page; for gifts received on behalf of business accounts only|
|can_be_transferred|True|*Optional*. *True*, if the gift can be transferred to another owner; for gifts received on behalf of business accounts only|
|transfer_star_count|Integer|*Optional*. Number of Telegram Stars that must be paid to transfer the gift; omitted if the bot cannot transfer the gift|
|next_transfer_date|Integer|*Optional*. Point in time (Unix timestamp) when the gift can be transferred. If it is in the past, then the gift can be transferred now.|

<!-- hew:origin /bots/api/types/paidmedia.md -->
# PaidMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMedia](/bots/api#paidmedia).

This object describes paid media. Currently, it can be one of

* [PaidMediaLivePhoto](/bots/api/types/paidmedialivephoto.md)
* [PaidMediaPhoto](/bots/api/types/paidmediaphoto.md)
* [PaidMediaPreview](/bots/api/types/paidmediapreview.md)
* [PaidMediaVideo](/bots/api/types/paidmediavideo.md)

<!-- hew:origin /bots/api/types/paidmediainfo.md -->
# PaidMediaInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMediaInfo](/bots/api#paidmediainfo).

Describes the paid media added to a message.

|Field|Type|Description|
|-----------|
|star_count|Integer|The number of Telegram Stars that must be paid to buy access to the media|
|paid_media|Array of [PaidMedia](/bots/api/types/paidmedia.md)|Information about the paid media|

<!-- hew:origin /bots/api/types/paidmedialivephoto.md -->
# PaidMediaLivePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMediaLivePhoto](/bots/api#paidmedialivephoto).

The paid media is a [live photo](/bots/api/types/livephoto.md).

|Field|Type|Description|
|-----------|
|type|String|Type of the paid media, always "live_photo"|
|live_photo|[LivePhoto](/bots/api/types/livephoto.md)|The photo|

<!-- hew:origin /bots/api/types/paidmediaphoto.md -->
# PaidMediaPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMediaPhoto](/bots/api#paidmediaphoto).

The paid media is a photo.

|Field|Type|Description|
|-----------|
|type|String|Type of the paid media, always "photo"|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|The photo|

<!-- hew:origin /bots/api/types/paidmediapreview.md -->
# PaidMediaPreview

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMediaPreview](/bots/api#paidmediapreview).

The paid media isn't available before the payment.

|Field|Type|Description|
|-----------|
|type|String|Type of the paid media, always "preview"|
|width|Integer|*Optional*. Media width as defined by the sender|
|height|Integer|*Optional*. Media height as defined by the sender|
|duration|Integer|*Optional*. Duration of the media in seconds as defined by the sender|

<!-- hew:origin /bots/api/types/paidmediapurchased.md -->
# PaidMediaPurchased

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMediaPurchased](/bots/api#paidmediapurchased).

This object contains information about a paid media purchase.

|Field|Type|Description|
|-----------|
|from|[User](/bots/api/types/user.md)|User who purchased the media|
|paid_media_payload|String|Bot-specified paid media payload|

<!-- hew:origin /bots/api/types/paidmediavideo.md -->
# PaidMediaVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMediaVideo](/bots/api#paidmediavideo).

The paid media is a video.

|Field|Type|Description|
|-----------|
|type|String|Type of the paid media, always "video"|
|video|[Video](/bots/api/types/video.md)|The video|

<!-- hew:origin /bots/api/types/paidmessagepricechanged.md -->
# PaidMessagePriceChanged

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMessagePriceChanged](/bots/api#paidmessagepricechanged).

Describes a service message about a change in the price of paid messages within a chat.

|Field|Type|Description|
|-----------|
|paid_message_star_count|Integer|The new number of Telegram Stars that must be paid by non-administrator users of the supergroup chat for each sent message|

<!-- hew:origin /bots/api/types/paidmessageswaived.md -->
# PaidMessagesWaived

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PaidMessagesWaived](/bots/api#paidmessageswaived).

Describes a service message about the sender of the message using a link of the other user, which allows sending messages to the user without paying Telegram Stars. Currently holds no information.

<!-- hew:origin /bots/api/types/passportdata.md -->
# PassportData

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportData](/bots/api#passportdata).

Describes Telegram Passport data shared with the bot by the user.

|Field|Type|Description|
|-----------|
|data|Array of [EncryptedPassportElement](/bots/api/types/encryptedpassportelement.md)|Array with information shared with the bot about documents and other Telegram Passport elements|
|credentials|[EncryptedCredentials](/bots/api/types/encryptedcredentials.md)|Encrypted credentials required to decrypt the data|

<!-- hew:origin /bots/api/types/passportelementerror.md -->
# PassportElementError

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementError](/bots/api#passportelementerror).

This object represents an error in the Telegram Passport element which was submitted that should be resolved by the user. It should be one of:

* [PassportElementErrorDataField](/bots/api/types/passportelementerrordatafield.md)
* [PassportElementErrorFrontSide](/bots/api/types/passportelementerrorfrontside.md)
* [PassportElementErrorReverseSide](/bots/api/types/passportelementerrorreverseside.md)
* [PassportElementErrorSelfie](/bots/api/types/passportelementerrorselfie.md)
* [PassportElementErrorFile](/bots/api/types/passportelementerrorfile.md)
* [PassportElementErrorFiles](/bots/api/types/passportelementerrorfiles.md)
* [PassportElementErrorTranslationFile](/bots/api/types/passportelementerrortranslationfile.md)
* [PassportElementErrorTranslationFiles](/bots/api/types/passportelementerrortranslationfiles.md)
* [PassportElementErrorUnspecified](/bots/api/types/passportelementerrorunspecified.md)

<!-- hew:origin /bots/api/types/passportelementerrordatafield.md -->
# PassportElementErrorDataField

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorDataField](/bots/api#passportelementerrordatafield).

Represents an issue in one of the data fields that was provided by the user. The error is considered resolved when the field's value changes.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *data*|
|type|String|The section of the user's Telegram Passport which has the error, one of "personal_details", "passport", "driver_license", "identity_card", "internal_passport", "address"|
|field_name|String|Name of the data field which has the error|
|data_hash|String|Base64-encoded data hash|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportelementerrorfile.md -->
# PassportElementErrorFile

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorFile](/bots/api#passportelementerrorfile).

Represents an issue with a document scan. The error is considered resolved when the file with the document scan changes.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *file*|
|type|String|The section of the user's Telegram Passport which has the issue, one of "utility_bill", "bank_statement", "rental_agreement", "passport_registration", "temporary_registration"|
|file_hash|String|Base64-encoded file hash|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportelementerrorfiles.md -->
# PassportElementErrorFiles

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorFiles](/bots/api#passportelementerrorfiles).

Represents an issue with a list of scans. The error is considered resolved when the list of files containing the scans changes.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *files*|
|type|String|The section of the user's Telegram Passport which has the issue, one of "utility_bill", "bank_statement", "rental_agreement", "passport_registration", "temporary_registration"|
|file_hashes|Array of String|List of base64-encoded file hashes|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportelementerrorfrontside.md -->
# PassportElementErrorFrontSide

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorFrontSide](/bots/api#passportelementerrorfrontside).

Represents an issue with the front side of a document. The error is considered resolved when the file with the front side of the document changes.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *front_side*|
|type|String|The section of the user's Telegram Passport which has the issue, one of "passport", "driver_license", "identity_card", "internal_passport"|
|file_hash|String|Base64-encoded hash of the file with the front side of the document|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportelementerrorreverseside.md -->
# PassportElementErrorReverseSide

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorReverseSide](/bots/api#passportelementerrorreverseside).

Represents an issue with the reverse side of a document. The error is considered resolved when the file with the reverse side of the document changes.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *reverse_side*|
|type|String|The section of the user's Telegram Passport which has the issue, one of "driver_license", "identity_card"|
|file_hash|String|Base64-encoded hash of the file with the reverse side of the document|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportelementerrorselfie.md -->
# PassportElementErrorSelfie

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorSelfie](/bots/api#passportelementerrorselfie).

Represents an issue with the selfie with a document. The error is considered resolved when the file with the selfie changes.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *selfie*|
|type|String|The section of the user's Telegram Passport which has the issue, one of "passport", "driver_license", "identity_card", "internal_passport"|
|file_hash|String|Base64-encoded hash of the file with the selfie|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportelementerrortranslationfile.md -->
# PassportElementErrorTranslationFile

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorTranslationFile](/bots/api#passportelementerrortranslationfile).

Represents an issue with one of the files that constitute the translation of a document. The error is considered resolved when the file changes.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *translation_file*|
|type|String|Type of element of the user's Telegram Passport which has the issue, one of "passport", "driver_license", "identity_card", "internal_passport", "utility_bill", "bank_statement", "rental_agreement", "passport_registration", "temporary_registration"|
|file_hash|String|Base64-encoded file hash|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportelementerrortranslationfiles.md -->
# PassportElementErrorTranslationFiles

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorTranslationFiles](/bots/api#passportelementerrortranslationfiles).

Represents an issue with the translated version of a document. The error is considered resolved when a file with the document translation changes.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *translation_files*|
|type|String|Type of element of the user's Telegram Passport which has the issue, one of "passport", "driver_license", "identity_card", "internal_passport", "utility_bill", "bank_statement", "rental_agreement", "passport_registration", "temporary_registration"|
|file_hashes|Array of String|List of base64-encoded file hashes|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportelementerrorunspecified.md -->
# PassportElementErrorUnspecified

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportElementErrorUnspecified](/bots/api#passportelementerrorunspecified).

Represents an issue in an unspecified place. The error is considered resolved when new data is added.

|Field|Type|Description|
|-----------|
|source|String|Error source, must be *unspecified*|
|type|String|Type of element of the user's Telegram Passport which has the issue|
|element_hash|String|Base64-encoded element hash|
|message|String|Error message|

<!-- hew:origin /bots/api/types/passportfile.md -->
# PassportFile

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PassportFile](/bots/api#passportfile).

This object represents a file uploaded to Telegram Passport. Currently all Telegram Passport files are in JPEG format when decrypted and don't exceed 10MB.

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|file_size|Integer|File size in bytes|
|file_date|Integer|Unix time when the file was uploaded|

<!-- hew:origin /bots/api/types/photosize.md -->
# PhotoSize

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PhotoSize](/bots/api#photosize).

This object represents one size of a photo or a [file](/bots/api/types/document.md) / [sticker](/bots/api/types/sticker.md) thumbnail.

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|width|Integer|Photo width|
|height|Integer|Photo height|
|file_size|Integer|*Optional*. File size in bytes|

<!-- hew:origin /bots/api/types/poll.md -->
# Poll

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Poll](/bots/api#poll).

This object contains information about a poll.

|Field|Type|Description|
|-----------|
|id|String|Unique poll identifier|
|question|String|Poll question, 1-300 characters|
|question_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the *question*. Currently, only custom emoji entities are allowed in poll questions|
|options|Array of [PollOption](/bots/api/types/polloption.md)|List of poll options|
|total_voter_count|Integer|Total number of users that voted in the poll|
|is_closed|Boolean|*True*, if the poll is closed|
|is_anonymous|Boolean|*True*, if the poll is anonymous|
|type|String|Poll type, currently can be "regular" or "quiz"|
|allows_multiple_answers|Boolean|*True*, if the poll allows multiple answers|
|allows_revoting|Boolean|*True*, if the poll allows changing the chosen answer options|
|members_only|Boolean|*True*, if voting is limited to users who have been members of the chat where the poll was originally sent for more than 24 hours|
|country_codes|Array of String|*Optional*. A list of two-letter [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country codes indicating the countries from which users can vote in the poll. The country code "FT" is used for users with anonymous numbers. If omitted, then users from any country can participate in the poll.|
|correct_option_ids|Array of Integer|*Optional*. Array of 0-based identifiers of the correct answer options. Available only for polls in quiz mode which are closed or were sent (not forwarded) by the bot or to the private chat with the bot.|
|explanation|String|*Optional*. Text that is shown when a user chooses an incorrect answer or taps on the lamp icon in a quiz-style poll, 0-200 characters|
|explanation_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities like usernames, URLs, bot commands, etc. that appear in the *explanation*|
|explanation_media|[PollMedia](/bots/api/types/pollmedia.md)|*Optional*. Media added to the quiz explanation|
|open_period|Integer|*Optional*. Amount of time in seconds the poll will be active after creation|
|close_date|Integer|*Optional*. Point in time (Unix timestamp) when the poll will be automatically closed|
|description|String|*Optional*. Description of the poll; for polls inside the [Message](/bots/api/types/message.md) object only|
|description_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities like usernames, URLs, bot commands, etc. that appear in the description|
|media|[PollMedia](/bots/api/types/pollmedia.md)|*Optional*. Media added to the poll description; for polls inside the [Message](/bots/api/types/message.md) object only|

<!-- hew:origin /bots/api/types/pollanswer.md -->
# PollAnswer

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PollAnswer](/bots/api#pollanswer).

This object represents an answer of a user in a non-anonymous poll.

|Field|Type|Description|
|-----------|
|poll_id|String|Unique poll identifier|
|voter_chat|[Chat](/bots/api/types/chat.md)|*Optional*. The chat that changed the answer to the poll, if the voter is anonymous|
|user|[User](/bots/api/types/user.md)|*Optional*. The user that changed the answer to the poll, if the voter isn't anonymous|
|option_ids|Array of Integer|0-based identifiers of chosen answer options. May be empty if the vote was retracted.|
|option_persistent_ids|Array of String|Persistent identifiers of the chosen answer options. May be empty if the vote was retracted.|

<!-- hew:origin /bots/api/types/pollmedia.md -->
# PollMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PollMedia](/bots/api#pollmedia).

At most **one** of the optional fields can be present in any given object.

|Field|Type|Description|
|-----------|
|animation|[Animation](/bots/api/types/animation.md)|*Optional*. Media is an animation, information about the animation|
|audio|[Audio](/bots/api/types/audio.md)|*Optional*. Media is an audio file, information about the file; currently, can't be received in a poll option|
|document|[Document](/bots/api/types/document.md)|*Optional*. Media is a general file, information about the file; currently, can't be received in a poll option|
|link|[Link](/bots/api/types/link.md)|*Optional*. The HTTP link attached to the poll option|
|live_photo|[LivePhoto](/bots/api/types/livephoto.md)|*Optional*. Media is a live photo, information about the live photo|
|location|[Location](/bots/api/types/location.md)|*Optional*. Media is a shared location, information about the location|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|*Optional*. Media is a photo, available sizes of the photo|
|sticker|[Sticker](/bots/api/types/sticker.md)|*Optional*. Media is a sticker, information about the sticker; currently, for poll options only|
|venue|[Venue](/bots/api/types/venue.md)|*Optional*. Media is a venue, information about the venue|
|video|[Video](/bots/api/types/video.md)|*Optional*. Media is a video, information about the video|

<!-- hew:origin /bots/api/types/polloption.md -->
# PollOption

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PollOption](/bots/api#polloption).

This object contains information about one answer option in a poll.

|Field|Type|Description|
|-----------|
|persistent_id|String|Unique identifier of the option, persistent on option addition and deletion|
|text|String|Option text, 1-100 characters|
|text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the option *text*. Currently, only custom emoji entities are allowed in poll option texts|
|media|[PollMedia](/bots/api/types/pollmedia.md)|*Optional*. Media added to the poll option|
|voter_count|Integer|Number of users who voted for this option; may be 0 if unknown|
|added_by_user|[User](/bots/api/types/user.md)|*Optional*. User who added the option; omitted if the option wasn't added by a user after poll creation|
|added_by_chat|[Chat](/bots/api/types/chat.md)|*Optional*. Chat that added the option; omitted if the option wasn't added by a chat after poll creation|
|addition_date|Integer|*Optional*. Point in time (Unix timestamp) when the option was added; omitted if the option existed in the original poll|

<!-- hew:origin /bots/api/types/polloptionadded.md -->
# PollOptionAdded

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PollOptionAdded](/bots/api#polloptionadded).

Describes a service message about an option added to a poll.

|Field|Type|Description|
|-----------|
|poll_message|[MaybeInaccessibleMessage](/bots/api/types/maybeinaccessiblemessage.md)|*Optional*. Message containing the poll to which the option was added, if known. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|option_persistent_id|String|Unique identifier of the added option|
|option_text|String|Option text|
|option_text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the *option_text*|

<!-- hew:origin /bots/api/types/polloptiondeleted.md -->
# PollOptionDeleted

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PollOptionDeleted](/bots/api#polloptiondeleted).

Describes a service message about an option deleted from a poll.

|Field|Type|Description|
|-----------|
|poll_message|[MaybeInaccessibleMessage](/bots/api/types/maybeinaccessiblemessage.md)|*Optional*. Message containing the poll from which the option was deleted, if known. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|option_persistent_id|String|Unique identifier of the deleted option|
|option_text|String|Option text|
|option_text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the *option_text*|

<!-- hew:origin /bots/api/types/precheckoutquery.md -->
# PreCheckoutQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PreCheckoutQuery](/bots/api#precheckoutquery).

This object contains information about an incoming pre-checkout query.

|Field|Type|Description|
|-----------|
|id|String|Unique query identifier|
|from|[User](/bots/api/types/user.md)|User who sent the query|
|currency|String|Three-letter ISO 4217 [currency](/bots/payments.md#supported-currencies) code, or "XTR" for payments in [Telegram Stars](https://t.me/BotNews/90)|
|total_amount|Integer|Total price in the *smallest units* of the currency (integer, **not** float/double). For example, for a price of `US$ 1.45`, `total_amount = 145`. See the *exp* parameter in [currencies.json](/bots/payments/currencies.json); it shows the number of digits past the decimal point for each currency (2 for the majority of currencies).|
|invoice_payload|String|Bot-specified invoice payload|
|shipping_option_id|String|*Optional*. Identifier of the shipping option chosen by the user|
|order_info|[OrderInfo](/bots/api/types/orderinfo.md)|*Optional*. Order information provided by the user|

<!-- hew:origin /bots/api/types/preparedinlinemessage.md -->
# PreparedInlineMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PreparedInlineMessage](/bots/api#preparedinlinemessage).

Describes an inline message to be sent by a user of a Mini App.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier of the prepared message|
|expiration_date|Integer|Expiration date of the prepared message, in Unix time. Expired prepared messages can no longer be used.|

<!-- hew:origin /bots/api/types/preparedkeyboardbutton.md -->
# PreparedKeyboardButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [PreparedKeyboardButton](/bots/api#preparedkeyboardbutton).

Describes a keyboard button to be used by a user of a Mini App.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier of the keyboard button|

<!-- hew:origin /bots/api/types/proximityalerttriggered.md -->
# ProximityAlertTriggered

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ProximityAlertTriggered](/bots/api#proximityalerttriggered).

This object represents the content of a service message, sent whenever a user in the chat triggers a proximity alert set by another user.

|Field|Type|Description|
|-----------|
|traveler|[User](/bots/api/types/user.md)|User that triggered the alert|
|watcher|[User](/bots/api/types/user.md)|User that set the alert|
|distance|Integer|The distance between the users|

<!-- hew:origin /bots/api/types/reactioncount.md -->
# ReactionCount

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ReactionCount](/bots/api#reactioncount).

Represents a reaction added to a message along with the number of times it was added.

|Field|Type|Description|
|-----------|
|type|[ReactionType](/bots/api/types/reactiontype.md)|Type of the reaction|
|total_count|Integer|Number of times the reaction was added|

<!-- hew:origin /bots/api/types/reactiontype.md -->
# ReactionType

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ReactionType](/bots/api#reactiontype).

This object describes the type of a reaction. Currently, it can be one of

* [ReactionTypeEmoji](/bots/api/types/reactiontypeemoji.md)
* [ReactionTypeCustomEmoji](/bots/api/types/reactiontypecustomemoji.md)
* [ReactionTypePaid](/bots/api/types/reactiontypepaid.md)

<!-- hew:origin /bots/api/types/reactiontypecustomemoji.md -->
# ReactionTypeCustomEmoji

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ReactionTypeCustomEmoji](/bots/api#reactiontypecustomemoji).

The reaction is based on a custom emoji.

|Field|Type|Description|
|-----------|
|type|String|Type of the reaction, always "custom_emoji"|
|custom_emoji_id|String|Custom emoji identifier|

<!-- hew:origin /bots/api/types/reactiontypeemoji.md -->
# ReactionTypeEmoji

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ReactionTypeEmoji](/bots/api#reactiontypeemoji).

The reaction is based on an emoji.

|Field|Type|Description|
|-----------|
|type|String|Type of the reaction, always "emoji"|
|emoji|String|Reaction emoji. Currently, it can be one of "❤", "👍", "👎", "🔥", "🥰", "👏", "😁", "🤔", "🤯", "😱", "🤬", "😢", "🎉", "🤩", "🤮", "💩", "🙏", "👌", "🕊", "🤡", "🥱", "🥴", "😍", "🐳", "❤‍🔥", "🌚", "🌭", "💯", "🤣", "⚡", "🍌", "🏆", "💔", "🤨", "😐", "🍓", "🍾", "💋", "🖕", "😈", "😴", "😭", "🤓", "👻", "👨‍💻", "👀", "🎃", "🙈", "😇", "😨", "🤝", "✍", "🤗", "🫡", "🎅", "🎄", "☃", "💅", "🤪", "🗿", "🆒", "💘", "🙉", "🦄", "😘", "💊", "🙊", "😎", "👾", "🤷‍♂", "🤷", "🤷‍♀", "😡".|

<!-- hew:origin /bots/api/types/reactiontypepaid.md -->
# ReactionTypePaid

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ReactionTypePaid](/bots/api#reactiontypepaid).

The reaction is paid.

|Field|Type|Description|
|-----------|
|type|String|Type of the reaction, always "paid"|

<!-- hew:origin /bots/api/types/refundedpayment.md -->
# RefundedPayment

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RefundedPayment](/bots/api#refundedpayment).

This object contains basic information about a refunded payment.

|Field|Type|Description|
|-----------|
|currency|String|Three-letter ISO 4217 [currency](/bots/payments.md#supported-currencies) code, or "XTR" for payments in [Telegram Stars](https://t.me/BotNews/90). Currently, always "XTR".|
|total_amount|Integer|Total refunded price in the *smallest units* of the currency (integer, **not** float/double). For example, for a price of `US$ 1.45`, `total_amount = 145`. See the *exp* parameter in [currencies.json](/bots/payments/currencies.json); it shows the number of digits past the decimal point for each currency (2 for the majority of currencies).|
|invoice_payload|String|Bot-specified invoice payload|
|telegram_payment_charge_id|String|Telegram payment identifier|
|provider_payment_charge_id|String|*Optional*. Provider payment identifier|

<!-- hew:origin /bots/api/types/replykeyboardmarkup.md -->
# ReplyKeyboardMarkup

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ReplyKeyboardMarkup](/bots/api#replykeyboardmarkup).

This object represents a [custom keyboard](/bots/features.md#keyboards) with reply options (see [Introduction to bots](/bots/features.md#keyboards) for details and examples). Not supported in channels and for messages sent on behalf of a business account.

|Field|Type|Description|
|-----------|
|keyboard|Array of Array of [KeyboardButton](/bots/api/types/keyboardbutton.md)|Array of button rows, each represented by an Array of [KeyboardButton](/bots/api/types/keyboardbutton.md) objects|
|is_persistent|Boolean|*Optional*. Requests clients to always show the keyboard when the regular keyboard is hidden. Defaults to *False*, in which case the custom keyboard can be hidden and opened with a keyboard icon.|
|resize_keyboard|Boolean|*Optional*. Requests clients to resize the keyboard vertically for optimal fit (e.g., make the keyboard smaller if there are just two rows of buttons). Defaults to *False*, in which case the custom keyboard is always of the same height as the app's standard keyboard.|
|one_time_keyboard|Boolean|*Optional*. Requests clients to hide the keyboard as soon as it's been used. The keyboard will still be available, but clients will automatically display the usual letter-keyboard in the chat - the user can press a special button in the input field to see the custom keyboard again. Defaults to *False*.|
|input_field_placeholder|String|*Optional*. The placeholder to be shown in the input field when the keyboard is active; 1-64 characters|
|selective|Boolean|*Optional*. Use this parameter if you want to show the keyboard to specific users only. Targets: 1) users that are @mentioned in the *text* of the [Message](/bots/api/types/message.md) object; 2) if the bot's message is a reply to a message in the same chat and forum topic, sender of the original message.\
\
*Example:* A user requests to change the bot's language, and the bot replies to the request with a keyboard to select the new language. Other users in the group don't see the keyboard.|
|force_reply|Boolean|*Optional*. Pass *True* if the reply interface must be shown to the user, as if they had manually selected the bot's message and tapped 'Reply'|

<!-- hew:origin /bots/api/types/replykeyboardremove.md -->
# ReplyKeyboardRemove

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ReplyKeyboardRemove](/bots/api#replykeyboardremove).

Upon receiving a message with this object, Telegram clients will remove the current custom keyboard and display the default letter-keyboard. By default, custom keyboards are displayed until a new keyboard is sent by a bot. An exception is made for one-time keyboards that are hidden immediately after the user presses a button (see [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md)). Not supported in channels and for messages sent on behalf of a business account.

|Field|Type|Description|
|-----------|
|remove_keyboard|True|Requests clients to remove the custom keyboard (the user will not be able to summon this keyboard; if you want to hide the keyboard from sight but keep it accessible, use *one_time_keyboard* in [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md))|
|selective|Boolean|*Optional*. Use this parameter if you want to remove the keyboard for specific users only. Targets: 1) users that are @mentioned in the *text* of the [Message](/bots/api/types/message.md) object; 2) if the bot's message is a reply to a message in the same chat and forum topic, sender of the original message.\
\
*Example:* A user votes in a poll, and the bot returns a confirmation message in reply to the vote and removes the keyboard for that user, while still showing the keyboard with poll options to users who haven't voted yet.|

<!-- hew:origin /bots/api/types/replyparameters.md -->
# ReplyParameters

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ReplyParameters](/bots/api#replyparameters).

Describes reply parameters for the message that is being sent.

|Field|Type|Description|
|-----------|
|message_id|Integer|*Optional*. Identifier of the message that will be replied to in the current chat, or in the chat *chat_id* if it is specified. Required if *ephemeral_message_id* isn't specified.|
|chat_id|Integer or String|*Optional*. If the message to be replied to is from a different chat, unique identifier for the chat or username of the bot, supergroup, or channel in the format `@username`. Not supported for messages sent on behalf of a business account, messages from channel direct messages chats and ephemeral messages.|
|ephemeral_message_id|Integer|*Optional*. Identifier of the incoming ephemeral message that will be replied to in the current chat. A reply to an ephemeral message must itself be an ephemeral message. An ephemeral message may only be replied to within 15 seconds of being sent. Required if *message_id* isn't specified.|
|allow_sending_without_reply|Boolean|*Optional*. Pass *True* if the message should be sent even if the specified message to be replied to is not found. Always *False* for replies in another chat or forum topic, and sent ephemeral messages. Always *True* for messages sent on behalf of a business account.|
|quote|String|*Optional*. Quoted part of the message to be replied to; 0-1024 characters after entities parsing. The quote must be an exact substring of the message to be replied to, including *bold*, *italic*, *underline*, *strikethrough*, *spoiler*, *custom_emoji*, and *date_time* entities. The message will fail to send if the quote isn't found in the original message. Ignored for ephemeral messages.|
|quote_parse_mode|String|*Optional*. Mode for parsing entities in the quote. See [formatting options](/bots/api/formatting.md) for more details.|
|quote_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. A JSON-serialized list of special entities that appear in the quote. It can be specified instead of *quote_parse_mode*.|
|quote_rich_texts|Array of [RichText](/bots/api/types/richtext.md)|*Optional*. A JSON-serialized list of quoted parts of the [rich message](/bots/api/types/richmessage.md) to be replied to. Must contain one element for each quoted text of the message in the order of their appearance. Each of the following is a separate quoted text: the text of a paragraph, a heading, a preformatted block, a footer, or a mathematical expression; the text and the credit of a block quotation or a pull quotation; the summary of a details block; the caption and each cell of a table; the text and the credit of a caption of a media block, a collage, a slideshow, or a map. Texts of blocks nested in lists, block quotations, details, collages, and slideshows are separate quoted texts too. The first and the last elements can contain only a part of the corresponding text; all other elements must contain the whole text. Formatting of the quoted parts must be kept, and rich texts must be nested in the same way as in the message received from the server. Mathematical expressions must be quoted entirely. Buttons in [RichBlockButtons](/bots/api/types/richblockbuttons.md), anchors and dividers can't be quoted. Up to 32 quoted texts with a total length of up to 1024 characters can be specified. Only plain text, [RichTextBold](/bots/api/types/richtextbold.md), [RichTextItalic](/bots/api/types/richtextitalic.md), [RichTextUnderline](/bots/api/types/richtextunderline.md), [RichTextStrikethrough](/bots/api/types/richtextstrikethrough.md), [RichTextSpoiler](/bots/api/types/richtextspoiler.md), [RichTextSubscript](/bots/api/types/richtextsubscript.md), [RichTextSuperscript](/bots/api/types/richtextsuperscript.md), [RichTextDateTime](/bots/api/types/richtextdatetime.md), [RichTextCustomEmoji](/bots/api/types/richtextcustomemoji.md), [RichTextMathematicalExpression](/bots/api/types/richtextmathematicalexpression.md), and arrays of them are kept in the quote; other rich text types are replaced with their text. If non-empty, then *quote*, *quote_parse_mode* and *quote_entities* are ignored.|
|quote_position|Integer|*Optional*. Position of the quote in the original message in UTF-16 code units. For quotes from rich messages, it is the position in the text formed by joining plain texts of all quotable texts of the message, separated by line feeds.|
|checklist_task_id|Integer|*Optional*. Identifier of the specific checklist task to be replied to|
|poll_option_id|String|*Optional*. Persistent identifier of the specific poll option to be replied to|

<!-- hew:origin /bots/api/types/responseparameters.md -->
# ResponseParameters

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ResponseParameters](/bots/api#responseparameters).

Describes why a request was unsuccessful.

|Field|Type|Description|
|-----------|
|migrate_to_chat_id|Integer|*Optional*. The group has been migrated to a supergroup with the specified identifier. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this identifier.|
|retry_after|Integer|*Optional*. In case of exceeding flood control, the number of seconds left to wait before the request can be repeated|

<!-- hew:origin /bots/api/types/revenuewithdrawalstate.md -->
# RevenueWithdrawalState

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RevenueWithdrawalState](/bots/api#revenuewithdrawalstate).

This object describes the state of a revenue withdrawal operation. Currently, it can be one of

* [RevenueWithdrawalStatePending](/bots/api/types/revenuewithdrawalstatepending.md)
* [RevenueWithdrawalStateSucceeded](/bots/api/types/revenuewithdrawalstatesucceeded.md)
* [RevenueWithdrawalStateFailed](/bots/api/types/revenuewithdrawalstatefailed.md)

<!-- hew:origin /bots/api/types/revenuewithdrawalstatefailed.md -->
# RevenueWithdrawalStateFailed

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RevenueWithdrawalStateFailed](/bots/api#revenuewithdrawalstatefailed).

The withdrawal failed and the transaction was refunded.

|Field|Type|Description|
|-----------|
|type|String|Type of the state, always "failed"|

<!-- hew:origin /bots/api/types/revenuewithdrawalstatepending.md -->
# RevenueWithdrawalStatePending

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RevenueWithdrawalStatePending](/bots/api#revenuewithdrawalstatepending).

The withdrawal is in progress.

|Field|Type|Description|
|-----------|
|type|String|Type of the state, always "pending"|

<!-- hew:origin /bots/api/types/revenuewithdrawalstatesucceeded.md -->
# RevenueWithdrawalStateSucceeded

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RevenueWithdrawalStateSucceeded](/bots/api#revenuewithdrawalstatesucceeded).

The withdrawal succeeded.

|Field|Type|Description|
|-----------|
|type|String|Type of the state, always "succeeded"|
|date|Integer|Date the withdrawal was completed in Unix time|
|url|String|An HTTPS URL that can be used to see transaction details|

<!-- hew:origin /bots/api/types/richblock.md -->
# RichBlock

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlock](/bots/api#richblock).

This object represents a block in a rich formatted message. Currently, it can be any of the following types:

* [RichBlockParagraph](/bots/api/types/richblockparagraph.md)
* [RichBlockSectionHeading](/bots/api/types/richblocksectionheading.md)
* [RichBlockPreformatted](/bots/api/types/richblockpreformatted.md)
* [RichBlockFooter](/bots/api/types/richblockfooter.md)
* [RichBlockDivider](/bots/api/types/richblockdivider.md)
* [RichBlockMathematicalExpression](/bots/api/types/richblockmathematicalexpression.md)
* [RichBlockAnchor](/bots/api/types/richblockanchor.md)
* [RichBlockList](/bots/api/types/richblocklist.md)
* [RichBlockBlockQuotation](/bots/api/types/richblockblockquotation.md)
* [RichBlockExpandableBlockQuotation](/bots/api/types/richblockexpandableblockquotation.md)
* [RichBlockPullQuotation](/bots/api/types/richblockpullquotation.md)
* [RichBlockCollage](/bots/api/types/richblockcollage.md)
* [RichBlockSlideshow](/bots/api/types/richblockslideshow.md)
* [RichBlockTable](/bots/api/types/richblocktable.md)
* [RichBlockDetails](/bots/api/types/richblockdetails.md)
* [RichBlockMap](/bots/api/types/richblockmap.md)
* [RichBlockButtons](/bots/api/types/richblockbuttons.md)
* [RichBlockAnimation](/bots/api/types/richblockanimation.md)
* [RichBlockAudio](/bots/api/types/richblockaudio.md)
* [RichBlockDocument](/bots/api/types/richblockdocument.md)
* [RichBlockPhoto](/bots/api/types/richblockphoto.md)
* [RichBlockVideo](/bots/api/types/richblockvideo.md)
* [RichBlockVoiceNote](/bots/api/types/richblockvoicenote.md)
* [RichBlockThinking](/bots/api/types/richblockthinking.md)

<!-- hew:origin /bots/api/types/richblockanchor.md -->
# RichBlockAnchor

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockAnchor](/bots/api#richblockanchor).

A block with an anchor, corresponding to the HTML tag `<a>` with the attribute `name`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "anchor"|
|name|String|The name of the anchor|

<!-- hew:origin /bots/api/types/richblockanimation.md -->
# RichBlockAnimation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockAnimation](/bots/api#richblockanimation).

A block with an animation, corresponding to the HTML tag `<video>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "animation"|
|animation|[Animation](/bots/api/types/animation.md)|The animation|
|has_spoiler|True|*Optional*. *True*, if the media preview is covered by a spoiler animation|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richblockaudio.md -->
# RichBlockAudio

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockAudio](/bots/api#richblockaudio).

A block with a music file, corresponding to the HTML tag `<audio>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "audio"|
|audio|[Audio](/bots/api/types/audio.md)|The audio|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richblockblockquotation.md -->
# RichBlockBlockQuotation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockBlockQuotation](/bots/api#richblockblockquotation).

A block quotation, corresponding to the HTML tag `<blockquote>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "blockquote"|
|blocks|Array of [RichBlock](/bots/api/types/richblock.md)|Content of the block|
|credit|[RichText](/bots/api/types/richtext.md)|*Optional*. Credit of the block|

<!-- hew:origin /bots/api/types/richblockbuttons.md -->
# RichBlockButtons

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockButtons](/bots/api#richblockbuttons).

A block containing a list of buttons that are shown in one row, corresponding to the custom HTML tag `<tg-button-row>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "buttons"|
|buttons|Array of [RichMessageButton](/bots/api/types/richmessagebutton.md)|The buttons|
|align|String|*Optional*. Horizontal alignment of the buttons. Currently, must be one of "left", "center", or "right".|

<!-- hew:origin /bots/api/types/richblockcaption.md -->
# RichBlockCaption

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockCaption](/bots/api#richblockcaption).

Caption of a rich formatted block.

|Field|Type|Description|
|-----------|
|text|[RichText](/bots/api/types/richtext.md)|Block caption|
|credit|[RichText](/bots/api/types/richtext.md)|*Optional*. Block credit which corresponds to the HTML tag &lt;cite&gt;|

<!-- hew:origin /bots/api/types/richblockcollage.md -->
# RichBlockCollage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockCollage](/bots/api#richblockcollage).

A collage, corresponding to the custom HTML tag `<tg-collage>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "collage"|
|blocks|Array of [RichBlock](/bots/api/types/richblock.md)|Elements of the collage|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richblockdetails.md -->
# RichBlockDetails

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockDetails](/bots/api#richblockdetails).

An expandable block for details disclosure, corresponding to the HTML tag `<details>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "details"|
|summary|[RichText](/bots/api/types/richtext.md)|Always shown summary of the block|
|blocks|Array of [RichBlock](/bots/api/types/richblock.md)|Content of the block|
|is_open|True|*Optional*. *True*, if the content of the block is visible by default|

<!-- hew:origin /bots/api/types/richblockdivider.md -->
# RichBlockDivider

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockDivider](/bots/api#richblockdivider).

A divider, corresponding to the HTML tag `<hr/>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "divider"|

<!-- hew:origin /bots/api/types/richblockdocument.md -->
# RichBlockDocument

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockDocument](/bots/api#richblockdocument).

A block with a general file, corresponding to the custom HTML tag `<tg-document>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "document"|
|document|[Document](/bots/api/types/document.md)|The document|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richblockexpandableblockquotation.md -->
# RichBlockExpandableBlockQuotation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockExpandableBlockQuotation](/bots/api#richblockexpandableblockquotation).

A block quotation, corresponding to the HTML tag `<blockquote>` with the custom attribute `"expandable"`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "expandable_blockquote"|
|blocks|Array of [RichBlock](/bots/api/types/richblock.md)|Content of the block|
|credit|[RichText](/bots/api/types/richtext.md)|*Optional*. Credit of the block|

<!-- hew:origin /bots/api/types/richblockfooter.md -->
# RichBlockFooter

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockFooter](/bots/api#richblockfooter).

A footer, corresponding to the HTML tag `<footer>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "footer"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|

<!-- hew:origin /bots/api/types/richblocklist.md -->
# RichBlockList

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockList](/bots/api#richblocklist).

A list of blocks, corresponding to the HTML tag `<ul>` or `<ol>` with multiple nested tags `<li>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "list"|
|items|Array of [RichBlockListItem](/bots/api/types/richblocklistitem.md)|Items of the list|

<!-- hew:origin /bots/api/types/richblocklistitem.md -->
# RichBlockListItem

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockListItem](/bots/api#richblocklistitem).

An item of a list.

|Field|Type|Description|
|-----------|
|label|String|Label of the item|
|blocks|Array of [RichBlock](/bots/api/types/richblock.md)|The content of the item|
|has_checkbox|True|*Optional*. *True*, if the item has a checkbox|
|is_checked|True|*Optional*. *True*, if the item has a checked checkbox|
|value|Integer|*Optional*. For ordered lists, the numeric value of the item label|
|type|String|*Optional*. For ordered lists, the type of the item label; must be one of "a" for lowercase letters, "A" for uppercase letters, "i" for lowercase Roman numerals, "I" for uppercase Roman numerals, or "1" for decimal numbers|

<!-- hew:origin /bots/api/types/richblockmap.md -->
# RichBlockMap

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockMap](/bots/api#richblockmap).

A block with a map, corresponding to the custom HTML tag `<tg-map>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "map"|
|location|[Location](/bots/api/types/location.md)|Location of the center of the map|
|zoom|Integer|Map zoom level|
|width|Integer|Expected width of the map|
|height|Integer|Expected height of the map|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richblockmathematicalexpression.md -->
# RichBlockMathematicalExpression

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockMathematicalExpression](/bots/api#richblockmathematicalexpression).

A block with a mathematical expression in LaTeX format, corresponding to the custom HTML tag `<tg-math-block>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "mathematical_expression"|
|expression|String|The mathematical expression in LaTeX format|

<!-- hew:origin /bots/api/types/richblockparagraph.md -->
# RichBlockParagraph

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockParagraph](/bots/api#richblockparagraph).

A text paragraph, corresponding to the HTML tag `<p>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "paragraph"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|

<!-- hew:origin /bots/api/types/richblockphoto.md -->
# RichBlockPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockPhoto](/bots/api#richblockphoto).

A block with a photo, corresponding to the HTML tag `<img>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "photo"|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|Available sizes of the photo|
|has_spoiler|True|*Optional*. *True*, if the media preview is covered by a spoiler animation|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richblockpreformatted.md -->
# RichBlockPreformatted

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockPreformatted](/bots/api#richblockpreformatted).

A preformatted text block, corresponding to the nested HTML tags `<pre>` and `<code>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "pre"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|
|language|String|*Optional*. The programming language of the text|

<!-- hew:origin /bots/api/types/richblockpullquotation.md -->
# RichBlockPullQuotation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockPullQuotation](/bots/api#richblockpullquotation).

A quotation with centered text, loosely corresponding to the HTML tag `<aside>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "pullquote"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|
|credit|[RichText](/bots/api/types/richtext.md)|*Optional*. Credit of the block|

<!-- hew:origin /bots/api/types/richblocksectionheading.md -->
# RichBlockSectionHeading

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockSectionHeading](/bots/api#richblocksectionheading).

A section heading, corresponding to the HTML tags `<h1>`, `<h2>`, `<h3>`, `<h4>`, `<h5>`, or `<h6>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "heading"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block|
|size|Integer|Relative size of the text font; 1-6, 1 is the largest, 6 is the smallest|

<!-- hew:origin /bots/api/types/richblockslideshow.md -->
# RichBlockSlideshow

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockSlideshow](/bots/api#richblockslideshow).

A slideshow, corresponding to the custom HTML tag `<tg-slideshow>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "slideshow"|
|blocks|Array of [RichBlock](/bots/api/types/richblock.md)|Elements of the slideshow|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richblocktable.md -->
# RichBlockTable

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockTable](/bots/api#richblocktable).

A table, corresponding to the HTML tag `<table>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "table"|
|cells|Array of Array of [RichBlockTableCell](/bots/api/types/richblocktablecell.md)|Cells of the table|
|is_bordered|True|*Optional*. *True*, if the table has borders|
|is_striped|True|*Optional*. *True*, if the table is striped|
|is_compact|True|*Optional*. *True*, if table cells have smaller indents|
|caption|[RichText](/bots/api/types/richtext.md)|*Optional*. Caption of the table|

<!-- hew:origin /bots/api/types/richblocktablecell.md -->
# RichBlockTableCell

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockTableCell](/bots/api#richblocktablecell).

Cell in a table.

|Field|Type|Description|
|-----------|
|text|[RichText](/bots/api/types/richtext.md)|*Optional*. Text in the cell. If omitted, then the cell is invisible.|
|is_header|True|*Optional*. *True*, if the cell is a header cell|
|colspan|Integer|*Optional*. The number of columns the cell spans if it is bigger than 1|
|rowspan|Integer|*Optional*. The number of rows the cell spans if it is bigger than 1|
|align|String|Horizontal cell content alignment. Currently, must be one of "left", "center", or "right".|
|valign|String|Vertical cell content alignment. Currently, must be one of "top", "middle", or "bottom".|

<!-- hew:origin /bots/api/types/richblockthinking.md -->
# RichBlockThinking

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockThinking](/bots/api#richblockthinking).

A block with a "Thinking..." placeholder, corresponding to the custom HTML tag `<tg-thinking>`. The block may be used only in [sendRichMessageDraft](/bots/api/methods/sendrichmessagedraft.md); therefore, it can't be received in messages. See [https://t.me/addemoji/AIActions](https://t.me/addemoji/AIActions) for examples of custom emoji that are recommended for usage in the block.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "thinking"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the block. See [https://t.me/addemoji/AIActions](https://t.me/addemoji/AIActions) for examples of custom emoji that are recommended for usage in the block.|

<!-- hew:origin /bots/api/types/richblockvideo.md -->
# RichBlockVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockVideo](/bots/api#richblockvideo).

A block with a video, corresponding to the HTML tag `<video>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "video"|
|video|[Video](/bots/api/types/video.md)|The video|
|has_spoiler|True|*Optional*. *True*, if the media preview is covered by a spoiler animation|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richblockvoicenote.md -->
# RichBlockVoiceNote

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichBlockVoiceNote](/bots/api#richblockvoicenote).

A block with a voice note, corresponding to the HTML tag `<audio>`.

|Field|Type|Description|
|-----------|
|type|String|Type of the block, always "voice_note"|
|voice_note|[Voice](/bots/api/types/voice.md)|The voice note|
|caption|[RichBlockCaption](/bots/api/types/richblockcaption.md)|*Optional*. Caption of the block|

<!-- hew:origin /bots/api/types/richmessage.md -->
# RichMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichMessage](/bots/api#richmessage).

Rich formatted message.

|Field|Type|Description|
|-----------|
|blocks|Array of [RichBlock](/bots/api/types/richblock.md)|Content of the message|
|is_rtl|Boolean|*Optional*. *True*, if the rich message must be shown right-to-left|

<!-- hew:origin /bots/api/types/richmessagebutton.md -->
# RichMessageButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichMessageButton](/bots/api#richmessagebutton).

This object represents a button in a [RichMessage](/bots/api/types/richmessage.md). Exactly one of the fields other than *text* and *style* must be used to specify the type of the button.

|Field|Type|Description|
|-----------|
|text|[RichText](/bots/api/types/richtext.md)|Text of the button. May contain only plain text, [RichTextCustomEmoji](/bots/api/types/richtextcustomemoji.md) and [RichTextDateTime](/bots/api/types/richtextdatetime.md) entities.|
|style|String|*Optional*. Style of the button. Must be one of "danger", "success", "primary", or "link" (the button is shown as a regular link without borders). Apps may use theme-specific colors for the button background and text based on the style. The style "link" is allowed only for callback buttons.|
|url|String|*Optional*. HTTP or tg:// URL to be opened when the button is pressed. Links `tg://user?id=<user_id>` can be used to mention a user by their identifier without using a username, if this is allowed by their privacy settings.|
|callback_data|String|*Optional*. Data to be sent in a [callback query](/bots/api/types/callbackquery.md) to the bot when the button is pressed, 1-64 bytes|
|web_app|[WebAppInfo](/bots/api/types/webappinfo.md)|*Optional*. Description of the [Web App](/bots/webapps.md) that will be launched when the user presses the button. The Web App will be able to send an arbitrary message on behalf of the user using the method [answerWebAppQuery](/bots/api/methods/answerwebappquery.md). Available only in private chats between a user and the bot. Not supported for messages sent on behalf of a business account.|
|login_url|[LoginUrl](/bots/api/types/loginurl.md)|*Optional*. An HTTPS URL used to automatically authorize the user. Can be used as a replacement for the [Telegram Login Widget](/widgets/login.md). Not supported for ephemeral messages.|
|switch_inline_query|String|*Optional*. If set, pressing the button will prompt the user to select one of their chats, open that chat and insert the bot's username and the specified inline query in the input field. May be empty, in which case just the bot's username will be inserted. Not supported for messages sent in channel direct messages chats and on behalf of a business account.|
|switch_inline_query_current_chat|String|*Optional*. If set, pressing the button will insert the bot's username and the specified inline query in the current chat's input field. May be empty, in which case only the bot's username will be inserted. Not supported in channels and for messages sent in channel direct messages chats and on behalf of a business account.|
|switch_inline_query_chosen_chat|[SwitchInlineQueryChosenChat](/bots/api/types/switchinlinequerychosenchat.md)|*Optional*. If set, pressing the button will prompt the user to select one of their chats of the specified type, open that chat and insert the bot's username and the specified inline query in the input field. Not supported for messages sent in channel direct messages chats and on behalf of a business account.|
|copy_text|[CopyTextButton](/bots/api/types/copytextbutton.md)|*Optional*. A button that copies the specified text to the clipboard|
|disabled|[DisabledButton](/bots/api/types/disabledbutton.md)|*Optional*. If set, then the button is disabled and does nothing|

<!-- hew:origin /bots/api/types/richtext.md -->
# RichText

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichText](/bots/api#richtext).

This object represents a rich formatted text. Currently, it can be either a String for plain text, an Array of [RichText](/bots/api/types/richtext.md), or any of the following types:

* [RichTextBold](/bots/api/types/richtextbold.md)
* [RichTextItalic](/bots/api/types/richtextitalic.md)
* [RichTextUnderline](/bots/api/types/richtextunderline.md)
* [RichTextStrikethrough](/bots/api/types/richtextstrikethrough.md)
* [RichTextSpoiler](/bots/api/types/richtextspoiler.md)
* [RichTextDateTime](/bots/api/types/richtextdatetime.md)
* [RichTextTextMention](/bots/api/types/richtexttextmention.md)
* [RichTextSubscript](/bots/api/types/richtextsubscript.md)
* [RichTextSuperscript](/bots/api/types/richtextsuperscript.md)
* [RichTextMarked](/bots/api/types/richtextmarked.md)
* [RichTextCode](/bots/api/types/richtextcode.md)
* [RichTextCustomEmoji](/bots/api/types/richtextcustomemoji.md)
* [RichTextMathematicalExpression](/bots/api/types/richtextmathematicalexpression.md)
* [RichTextUrl](/bots/api/types/richtexturl.md)
* [RichTextEmailAddress](/bots/api/types/richtextemailaddress.md)
* [RichTextPhoneNumber](/bots/api/types/richtextphonenumber.md)
* [RichTextBankCardNumber](/bots/api/types/richtextbankcardnumber.md)
* [RichTextTonAddress](/bots/api/types/richtexttonaddress.md)
* [RichTextMention](/bots/api/types/richtextmention.md)
* [RichTextHashtag](/bots/api/types/richtexthashtag.md)
* [RichTextCashtag](/bots/api/types/richtextcashtag.md)
* [RichTextBotCommand](/bots/api/types/richtextbotcommand.md)
* [RichTextButton](/bots/api/types/richtextbutton.md)
* [RichTextAnchor](/bots/api/types/richtextanchor.md)
* [RichTextAnchorLink](/bots/api/types/richtextanchorlink.md)
* [RichTextReference](/bots/api/types/richtextreference.md)
* [RichTextReferenceLink](/bots/api/types/richtextreferencelink.md)

<!-- hew:origin /bots/api/types/richtextanchor.md -->
# RichTextAnchor

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextAnchor](/bots/api#richtextanchor).

An anchor.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "anchor"|
|name|String|The name of the anchor|

<!-- hew:origin /bots/api/types/richtextanchorlink.md -->
# RichTextAnchorLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextAnchorLink](/bots/api#richtextanchorlink).

A link to an anchor.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "anchor_link"|
|text|[RichText](/bots/api/types/richtext.md)|The link text|
|anchor_name|String|The name of the anchor. If the name is empty, then the link brings the user back to the top of the message.|

<!-- hew:origin /bots/api/types/richtextbankcardnumber.md -->
# RichTextBankCardNumber

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextBankCardNumber](/bots/api#richtextbankcardnumber).

A text with a bank card number.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "bank_card_number"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|bank_card_number|String|The bank card number|

<!-- hew:origin /bots/api/types/richtextbold.md -->
# RichTextBold

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextBold](/bots/api#richtextbold).

A bold text.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "bold"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtextbotcommand.md -->
# RichTextBotCommand

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextBotCommand](/bots/api#richtextbotcommand).

A bot command.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "bot_command"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|bot_command|String|The bot command|

<!-- hew:origin /bots/api/types/richtextbutton.md -->
# RichTextButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextButton](/bots/api#richtextbutton).

A button.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "button"|
|button|[RichMessageButton](/bots/api/types/richmessagebutton.md)|The button|

<!-- hew:origin /bots/api/types/richtextcashtag.md -->
# RichTextCashtag

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextCashtag](/bots/api#richtextcashtag).

A cashtag.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "cashtag"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|cashtag|String|The cashtag|

<!-- hew:origin /bots/api/types/richtextcode.md -->
# RichTextCode

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextCode](/bots/api#richtextcode).

A monowidth text.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "code"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtextcustomemoji.md -->
# RichTextCustomEmoji

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextCustomEmoji](/bots/api#richtextcustomemoji).

A custom emoji.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "custom_emoji"|
|custom_emoji_id|String|Unique identifier of the custom emoji. Use [getCustomEmojiStickers](/bots/api/methods/getcustomemojistickers.md) to get full information about the sticker.|
|alternative_text|String|Alternative emoji for the custom emoji|

<!-- hew:origin /bots/api/types/richtextdatetime.md -->
# RichTextDateTime

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextDateTime](/bots/api#richtextdatetime).

Formatted date and time.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "date_time"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|unix_time|Integer|The Unix time associated with the entity|
|date_time_format|String|The string that defines the formatting of the date and time. See [date-time entity formatting](/bots/api/formatting.md#date-time-entity-formatting) for more details.|

<!-- hew:origin /bots/api/types/richtextemailaddress.md -->
# RichTextEmailAddress

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextEmailAddress](/bots/api#richtextemailaddress).

A text with an email address.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "email_address"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|email_address|String|The email address|

<!-- hew:origin /bots/api/types/richtexthashtag.md -->
# RichTextHashtag

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextHashtag](/bots/api#richtexthashtag).

A hashtag.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "hashtag"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|hashtag|String|The hashtag|

<!-- hew:origin /bots/api/types/richtextitalic.md -->
# RichTextItalic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextItalic](/bots/api#richtextitalic).

An italicized text.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "italic"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtextmarked.md -->
# RichTextMarked

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextMarked](/bots/api#richtextmarked).

A marked text.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "marked"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtextmathematicalexpression.md -->
# RichTextMathematicalExpression

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextMathematicalExpression](/bots/api#richtextmathematicalexpression).

A mathematical expression.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "mathematical_expression"|
|expression|String|The expression in LaTeX format|

<!-- hew:origin /bots/api/types/richtextmention.md -->
# RichTextMention

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextMention](/bots/api#richtextmention).

A mention by a username.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "mention"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|username|String|The username|

<!-- hew:origin /bots/api/types/richtextphonenumber.md -->
# RichTextPhoneNumber

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextPhoneNumber](/bots/api#richtextphonenumber).

A text with a phone number.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "phone_number"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|phone_number|String|The phone number|

<!-- hew:origin /bots/api/types/richtextreference.md -->
# RichTextReference

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextReference](/bots/api#richtextreference).

A reference.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "reference"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the reference|
|name|String|The name of the reference|

<!-- hew:origin /bots/api/types/richtextreferencelink.md -->
# RichTextReferenceLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextReferenceLink](/bots/api#richtextreferencelink).

A link to a reference.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "reference_link"|
|text|[RichText](/bots/api/types/richtext.md)|The link text|
|reference_name|String|The name of the reference|

<!-- hew:origin /bots/api/types/richtextspoiler.md -->
# RichTextSpoiler

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextSpoiler](/bots/api#richtextspoiler).

A text covered by a spoiler.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "spoiler"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtextstrikethrough.md -->
# RichTextStrikethrough

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextStrikethrough](/bots/api#richtextstrikethrough).

A strikethrough text.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "strikethrough"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtextsubscript.md -->
# RichTextSubscript

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextSubscript](/bots/api#richtextsubscript).

A subscript text.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "subscript"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtextsuperscript.md -->
# RichTextSuperscript

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextSuperscript](/bots/api#richtextsuperscript).

A superscript text.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "superscript"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtexttextmention.md -->
# RichTextTextMention

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextTextMention](/bots/api#richtexttextmention).

A mention of a Telegram user by their identifier.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "text_mention"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|user|[User](/bots/api/types/user.md)|The mentioned user|

<!-- hew:origin /bots/api/types/richtexttonaddress.md -->
# RichTextTonAddress

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextTonAddress](/bots/api#richtexttonaddress).

An address in the TON blockchain.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "ton_address"|
|text|[RichText](/bots/api/types/richtext.md)|Text of the address|
|address|String|The address|

<!-- hew:origin /bots/api/types/richtextunderline.md -->
# RichTextUnderline

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextUnderline](/bots/api#richtextunderline).

An underlined text.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "underline"|
|text|[RichText](/bots/api/types/richtext.md)|The text|

<!-- hew:origin /bots/api/types/richtexturl.md -->
# RichTextUrl

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [RichTextUrl](/bots/api#richtexturl).

A text with a link.

|Field|Type|Description|
|-----------|
|type|String|Type of the rich text, always "url"|
|text|[RichText](/bots/api/types/richtext.md)|The text|
|url|String|URL of the link|

<!-- hew:origin /bots/api/types/sentguestmessage.md -->
# SentGuestMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SentGuestMessage](/bots/api#sentguestmessage).

Describes an inline message sent by a guest bot.

|Field|Type|Description|
|-----------|
|inline_message_id|String|Identifier of the sent inline message|

<!-- hew:origin /bots/api/types/sentwebappmessage.md -->
# SentWebAppMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SentWebAppMessage](/bots/api#sentwebappmessage).

Describes an inline message sent by a [Web App](/bots/webapps.md) on behalf of a user.

|Field|Type|Description|
|-----------|
|inline_message_id|String|*Optional*. Identifier of the sent inline message. Available only if there is an [inline keyboard](/bots/api/types/inlinekeyboardmarkup.md) attached to the message.|

<!-- hew:origin /bots/api/types/shareduser.md -->
# SharedUser

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SharedUser](/bots/api#shareduser).

This object contains information about a user that was shared with the bot using a [KeyboardButtonRequestUsers](/bots/api/types/keyboardbuttonrequestusers.md) button.

|Field|Type|Description|
|-----------|
|user_id|Integer|Identifier of the shared user. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so 64-bit integers or double-precision float types are safe for storing these identifiers. The bot may not have access to the user and could be unable to use this identifier, unless the user is already known to the bot by some other means.|
|first_name|String|*Optional*. First name of the user, if the name was requested by the bot|
|last_name|String|*Optional*. Last name of the user, if the name was requested by the bot|
|username|String|*Optional*. Username of the user, if the username was requested by the bot|
|photo|Array of [PhotoSize](/bots/api/types/photosize.md)|*Optional*. Available sizes of the chat photo, if the photo was requested by the bot|

<!-- hew:origin /bots/api/types/sharedwidgetquery.md -->
# SharedWidgetQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SharedWidgetQuery](/bots/api#sharedwidgetquery).

This object represents an incoming query from a forwarded message with a shared widget created by the bot. Use [answerWidgetQuery](/bots/api/methods/answerwidgetquery.md) to answer the query. Each user can send at most 5 queries per 5 seconds to the bot from all its widgets.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier for this query|
|from|[User](/bots/api/types/user.md)|Sender|
|type|[WidgetQueryType](/bots/api/types/widgetquerytype.md)|Type of the query|
|data|String|Data of the query, 1-64 bytes|
|widget_id|String|Unique identifier of the shared widget, which sent the query|

<!-- hew:origin /bots/api/types/shippingaddress.md -->
# ShippingAddress

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ShippingAddress](/bots/api#shippingaddress).

This object represents a shipping address.

|Field|Type|Description|
|-----------|
|country_code|String|Two-letter [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country code|
|state|String|State, if applicable|
|city|String|City|
|street_line1|String|First line for the address|
|street_line2|String|Second line for the address|
|post_code|String|Address post code|

<!-- hew:origin /bots/api/types/shippingoption.md -->
# ShippingOption

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ShippingOption](/bots/api#shippingoption).

This object represents one shipping option.

|Field|Type|Description|
|-----------|
|id|String|Shipping option identifier|
|title|String|Option title|
|prices|Array of [LabeledPrice](/bots/api/types/labeledprice.md)|List of price portions|

<!-- hew:origin /bots/api/types/shippingquery.md -->
# ShippingQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [ShippingQuery](/bots/api#shippingquery).

This object contains information about an incoming shipping query.

|Field|Type|Description|
|-----------|
|id|String|Unique query identifier|
|from|[User](/bots/api/types/user.md)|User who sent the query|
|invoice_payload|String|Bot-specified invoice payload|
|shipping_address|[ShippingAddress](/bots/api/types/shippingaddress.md)|User-specified shipping address|

<!-- hew:origin /bots/api/types/staramount.md -->
# StarAmount

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StarAmount](/bots/api#staramount).

Describes an amount of Telegram Stars.

|Field|Type|Description|
|-----------|
|amount|Integer|Integer amount of Telegram Stars, rounded to 0; can be negative|
|nanostar_amount|Integer|*Optional*. The number of 1/1000000000 shares of Telegram Stars; from -999999999 to 999999999; can be negative if and only if *amount* is non-positive|

<!-- hew:origin /bots/api/types/startransaction.md -->
# StarTransaction

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StarTransaction](/bots/api#startransaction).

Describes a Telegram Star transaction. Note that if the buyer initiates a chargeback with the payment provider from whom they acquired Stars (e.g., Apple, Google) following this transaction, the refunded Stars will be deducted from the bot's balance. This is outside of Telegram's control.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier of the transaction. Coincides with the identifier of the original transaction for refund transactions. Coincides with *SuccessfulPayment.telegram_payment_charge_id* for successful incoming payments from users.|
|amount|Integer|Integer amount of Telegram Stars transferred by the transaction|
|nanostar_amount|Integer|*Optional*. The number of 1/1000000000 shares of Telegram Stars transferred by the transaction; from 0 to 999999999|
|date|Integer|Date the transaction was created in Unix time|
|source|[TransactionPartner](/bots/api/types/transactionpartner.md)|*Optional*. Source of an incoming transaction (e.g., a user purchasing goods or services, Fragment refunding a failed withdrawal). Only for incoming transactions.|
|receiver|[TransactionPartner](/bots/api/types/transactionpartner.md)|*Optional*. Receiver of an outgoing transaction (e.g., a user for a purchase refund, Fragment for a withdrawal). Only for outgoing transactions.|

<!-- hew:origin /bots/api/types/startransactions.md -->
# StarTransactions

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StarTransactions](/bots/api#startransactions).

Contains a list of Telegram Star transactions.

|Field|Type|Description|
|-----------|
|transactions|Array of [StarTransaction](/bots/api/types/startransaction.md)|The list of transactions|

<!-- hew:origin /bots/api/types/sticker.md -->
# Sticker

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Sticker](/bots/api#sticker).

This object represents a sticker.

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|type|String|Type of the sticker, currently one of "regular", "mask", "custom_emoji". The type of the sticker is independent from its format, which is determined by the fields *is_animated* and *is_video*.|
|width|Integer|Sticker width|
|height|Integer|Sticker height|
|is_animated|Boolean|*True*, if the sticker is [animated](https://telegram.org/blog/animated-stickers)|
|is_video|Boolean|*True*, if the sticker is a [video sticker](https://telegram.org/blog/video-stickers-better-reactions)|
|thumbnail|[PhotoSize](/bots/api/types/photosize.md)|*Optional*. Sticker thumbnail in the .WEBP or .JPG format|
|emoji|String|*Optional*. Emoji associated with the sticker|
|set_name|String|*Optional*. Name of the sticker set to which the sticker belongs|
|premium_animation|[File](/bots/api/types/file.md)|*Optional*. For premium regular stickers, premium animation for the sticker|
|mask_position|[MaskPosition](/bots/api/types/maskposition.md)|*Optional*. For mask stickers, the position where the mask should be placed|
|custom_emoji_id|String|*Optional*. For custom emoji stickers, unique identifier of the custom emoji|
|needs_repainting|True|*Optional*. *True*, if the sticker must be repainted to a text color in messages, the color of the Telegram Premium badge in emoji status, white color on chat photos, or another appropriate color in other places|
|file_size|Integer|*Optional*. File size in bytes|

<!-- hew:origin /bots/api/types/stickerset.md -->
# StickerSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StickerSet](/bots/api#stickerset).

This object represents a sticker set.

|Field|Type|Description|
|-----------|
|name|String|Sticker set name|
|title|String|Sticker set title|
|sticker_type|String|Type of stickers in the set, currently one of "regular", "mask", "custom_emoji"|
|stickers|Array of [Sticker](/bots/api/types/sticker.md)|List of all set stickers|
|thumbnail|[PhotoSize](/bots/api/types/photosize.md)|*Optional*. Sticker set thumbnail in the .WEBP, .TGS, or .WEBM format|

<!-- hew:origin /bots/api/types/story.md -->
# Story

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Story](/bots/api#story).

This object represents a story.

|Field|Type|Description|
|-----------|
|chat|[Chat](/bots/api/types/chat.md)|Chat that posted the story|
|id|Integer|Unique identifier for the story in the chat|

<!-- hew:origin /bots/api/types/storyarea.md -->
# StoryArea

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StoryArea](/bots/api#storyarea).

Describes a clickable area on a story media.

|Field|Type|Description|
|-----------|
|position|[AreaPosition](/bots/api/types/areaposition.md)|Position of the area|
|type|[StoryAreaType](/bots/api/types/storyareatype.md)|Type of the area|

<!-- hew:origin /bots/api/types/storyareatype.md -->
# StoryAreaType

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StoryAreaType](/bots/api#storyareatype).

Describes the type of a clickable area on a story. Currently, it can be one of

* [StoryAreaTypeLocation](/bots/api/types/storyareatypelocation.md)
* [StoryAreaTypeSuggestedReaction](/bots/api/types/storyareatypesuggestedreaction.md)
* [StoryAreaTypeLink](/bots/api/types/storyareatypelink.md)
* [StoryAreaTypeWeather](/bots/api/types/storyareatypeweather.md)
* [StoryAreaTypeUniqueGift](/bots/api/types/storyareatypeuniquegift.md)

<!-- hew:origin /bots/api/types/storyareatypelink.md -->
# StoryAreaTypeLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StoryAreaTypeLink](/bots/api#storyareatypelink).

Describes a story area pointing to an HTTP or tg:// link. Currently, a story can have up to 3 link areas.

|Field|Type|Description|
|-----------|
|type|String|Type of the area, always "link"|
|url|String|HTTP or tg:// URL to be opened when the area is clicked|

<!-- hew:origin /bots/api/types/storyareatypelocation.md -->
# StoryAreaTypeLocation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StoryAreaTypeLocation](/bots/api#storyareatypelocation).

Describes a story area pointing to a location. Currently, a story can have up to 10 location areas.

|Field|Type|Description|
|-----------|
|type|String|Type of the area, always "location"|
|latitude|Float|Location latitude in degrees|
|longitude|Float|Location longitude in degrees|
|address|[LocationAddress](/bots/api/types/locationaddress.md)|*Optional*. Address of the location|

<!-- hew:origin /bots/api/types/storyareatypesuggestedreaction.md -->
# StoryAreaTypeSuggestedReaction

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StoryAreaTypeSuggestedReaction](/bots/api#storyareatypesuggestedreaction).

Describes a story area pointing to a suggested reaction. Currently, a story can have up to 5 suggested reaction areas.

|Field|Type|Description|
|-----------|
|type|String|Type of the area, always "suggested_reaction"|
|reaction_type|[ReactionType](/bots/api/types/reactiontype.md)|Type of the reaction|
|is_dark|Boolean|*Optional*. Pass *True* if the reaction area has a dark background|
|is_flipped|Boolean|*Optional*. Pass *True* if the reaction area corner is flipped|

<!-- hew:origin /bots/api/types/storyareatypeuniquegift.md -->
# StoryAreaTypeUniqueGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StoryAreaTypeUniqueGift](/bots/api#storyareatypeuniquegift).

Describes a story area pointing to a unique gift. Currently, a story can have at most 1 unique gift area.

|Field|Type|Description|
|-----------|
|type|String|Type of the area, always "unique_gift"|
|name|String|Unique name of the gift|

<!-- hew:origin /bots/api/types/storyareatypeweather.md -->
# StoryAreaTypeWeather

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [StoryAreaTypeWeather](/bots/api#storyareatypeweather).

Describes a story area containing weather information. Currently, a story can have up to 3 weather areas.

|Field|Type|Description|
|-----------|
|type|String|Type of the area, always "weather"|
|temperature|Float|Temperature, in degrees Celsius|
|emoji|String|Emoji representing the weather|
|background_color|Integer|A color of the area background in the ARGB format|

<!-- hew:origin /bots/api/types/successfulpayment.md -->
# SuccessfulPayment

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuccessfulPayment](/bots/api#successfulpayment).

This object contains basic information about a successful payment. Note that if the buyer initiates a chargeback with the relevant payment provider following this transaction, the funds may be debited from your balance. This is outside of Telegram's control.

|Field|Type|Description|
|-----------|
|currency|String|Three-letter ISO 4217 [currency](/bots/payments.md#supported-currencies) code, or "XTR" for payments in [Telegram Stars](https://t.me/BotNews/90)|
|total_amount|Integer|Total price in the *smallest units* of the currency (integer, **not** float/double). For example, for a price of `US$ 1.45`, `total_amount = 145`. See the *exp* parameter in [currencies.json](/bots/payments/currencies.json); it shows the number of digits past the decimal point for each currency (2 for the majority of currencies).|
|invoice_payload|String|Bot-specified invoice payload|
|subscription_expiration_date|Integer|*Optional*. Expiration date of the subscription, in Unix time; for recurring payments only|
|is_recurring|True|*Optional*. *True*, if the payment is a recurring payment for a subscription|
|is_first_recurring|True|*Optional*. *True*, if the payment is the first payment for a subscription|
|shipping_option_id|String|*Optional*. Identifier of the shipping option chosen by the user|
|order_info|[OrderInfo](/bots/api/types/orderinfo.md)|*Optional*. Order information provided by the user|
|telegram_payment_charge_id|String|Telegram payment identifier|
|provider_payment_charge_id|String|Provider payment identifier|

<!-- hew:origin /bots/api/types/suggestedpostapprovalfailed.md -->
# SuggestedPostApprovalFailed

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuggestedPostApprovalFailed](/bots/api#suggestedpostapprovalfailed).

Describes a service message about the failed approval of a suggested post. Currently, only caused by insufficient user funds at the time of approval.

|Field|Type|Description|
|-----------|
|suggested_post_message|[Message](/bots/api/types/message.md)|*Optional*. Message containing the suggested post whose approval has failed. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|price|[SuggestedPostPrice](/bots/api/types/suggestedpostprice.md)|Expected price of the post|

<!-- hew:origin /bots/api/types/suggestedpostapproved.md -->
# SuggestedPostApproved

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuggestedPostApproved](/bots/api#suggestedpostapproved).

Describes a service message about the approval of a suggested post.

|Field|Type|Description|
|-----------|
|suggested_post_message|[Message](/bots/api/types/message.md)|*Optional*. Message containing the suggested post. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|price|[SuggestedPostPrice](/bots/api/types/suggestedpostprice.md)|*Optional*. Amount paid for the post|
|send_date|Integer|Date when the post will be published|

<!-- hew:origin /bots/api/types/suggestedpostdeclined.md -->
# SuggestedPostDeclined

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuggestedPostDeclined](/bots/api#suggestedpostdeclined).

Describes a service message about the rejection of a suggested post.

|Field|Type|Description|
|-----------|
|suggested_post_message|[Message](/bots/api/types/message.md)|*Optional*. Message containing the suggested post. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|comment|String|*Optional*. Comment with which the post was declined|

<!-- hew:origin /bots/api/types/suggestedpostinfo.md -->
# SuggestedPostInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuggestedPostInfo](/bots/api#suggestedpostinfo).

Contains information about a suggested post.

|Field|Type|Description|
|-----------|
|state|String|State of the suggested post. Currently, it can be one of "pending", "approved", "declined".|
|price|[SuggestedPostPrice](/bots/api/types/suggestedpostprice.md)|*Optional*. Proposed price of the post. If the field is omitted, then the post is unpaid.|
|send_date|Integer|*Optional*. Proposed send date of the post. If the field is omitted, then the post can be published at any time within 30 days at the sole discretion of the user or administrator who approves it.|

<!-- hew:origin /bots/api/types/suggestedpostpaid.md -->
# SuggestedPostPaid

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuggestedPostPaid](/bots/api#suggestedpostpaid).

Describes a service message about a successful payment for a suggested post.

|Field|Type|Description|
|-----------|
|suggested_post_message|[Message](/bots/api/types/message.md)|*Optional*. Message containing the suggested post. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|currency|String|Currency in which the payment was made. Currently, one of "XTR" for Telegram Stars or "TON" for TON grams.|
|amount|Integer|*Optional*. The amount of the currency that was received by the channel in nanograms; for payments in TON grams only|
|star_amount|[StarAmount](/bots/api/types/staramount.md)|*Optional*. The amount of Telegram Stars that was received by the channel; for payments in Telegram Stars only|

<!-- hew:origin /bots/api/types/suggestedpostparameters.md -->
# SuggestedPostParameters

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuggestedPostParameters](/bots/api#suggestedpostparameters).

Contains parameters of a post that is being suggested by the bot.

|Field|Type|Description|
|-----------|
|price|[SuggestedPostPrice](/bots/api/types/suggestedpostprice.md)|*Optional*. Proposed price for the post. If the field is omitted, then the post is unpaid.|
|send_date|Integer|*Optional*. Proposed send date of the post. If specified, then the date must be between 300 seconds and 2678400 seconds (30 days) in the future. If the field is omitted, then the post can be published at any time within 30 days at the sole discretion of the user who approves it.|

<!-- hew:origin /bots/api/types/suggestedpostprice.md -->
# SuggestedPostPrice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuggestedPostPrice](/bots/api#suggestedpostprice).

Describes the price of a suggested post.

|Field|Type|Description|
|-----------|
|currency|String|Currency in which the post will be paid. Currently, must be one of "XTR" for Telegram Stars or "TON" for TON grams.|
|amount|Integer|The amount of the currency that will be paid for the post in the *smallest units* of the currency, i.e. Telegram Stars or nanograms. Currently, price in Telegram Stars must be between 5 and 100000, and price in nanograms must be between 10000000 and 10000000000000.|

<!-- hew:origin /bots/api/types/suggestedpostrefunded.md -->
# SuggestedPostRefunded

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SuggestedPostRefunded](/bots/api#suggestedpostrefunded).

Describes a service message about a payment refund for a suggested post.

|Field|Type|Description|
|-----------|
|suggested_post_message|[Message](/bots/api/types/message.md)|*Optional*. Message containing the suggested post. Note that the [Message](/bots/api/types/message.md) object in this field will not contain the *reply_to_message* field even if it itself is a reply.|
|reason|String|Reason for the refund. Currently, one of "post_deleted" if the post was deleted within 24 hours of being posted or removed from scheduled messages without being posted, or "payment_refunded" if the payer refunded their payment.|

<!-- hew:origin /bots/api/types/switchinlinequerychosenchat.md -->
# SwitchInlineQueryChosenChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [SwitchInlineQueryChosenChat](/bots/api#switchinlinequerychosenchat).

This object represents an inline button that switches the current user to inline mode in a chosen chat, with an optional default inline query.

|Field|Type|Description|
|-----------|
|query|String|*Optional*. The default inline query to be inserted in the input field. If left empty, only the bot's username will be inserted.|
|allow_user_chats|Boolean|*Optional*. *True*, if private chats with users can be chosen|
|allow_bot_chats|Boolean|*Optional*. *True*, if private chats with bots can be chosen|
|allow_group_chats|Boolean|*Optional*. *True*, if group and supergroup chats can be chosen|
|allow_channel_chats|Boolean|*Optional*. *True*, if channel chats can be chosen|

<!-- hew:origin /bots/api/types/textquote.md -->
# TextQuote

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TextQuote](/bots/api#textquote).

This object contains information about the quoted part of a message that is replied to by the given message.

|Field|Type|Description|
|-----------|
|text|String|Text of the quoted part of a message that is replied to by the given message; may be empty if the quote was chosen from a rich message|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the quote. Currently, only *bold*, *italic*, *underline*, *strikethrough*, *spoiler*, *custom_emoji*, and *date_time* entities are kept in quotes.|
|rich_texts|Array of [RichText](/bots/api/types/richtext.md)|*Optional*. Rich text of the quote if it was chosen from a [rich message](/bots/api/types/richmessage.md). May contain only plain text, [RichTextBold](/bots/api/types/richtextbold.md), [RichTextItalic](/bots/api/types/richtextitalic.md), [RichTextUnderline](/bots/api/types/richtextunderline.md), [RichTextStrikethrough](/bots/api/types/richtextstrikethrough.md), [RichTextSpoiler](/bots/api/types/richtextspoiler.md), [RichTextSubscript](/bots/api/types/richtextsubscript.md), [RichTextSuperscript](/bots/api/types/richtextsuperscript.md), [RichTextDateTime](/bots/api/types/richtextdatetime.md), [RichTextCustomEmoji](/bots/api/types/richtextcustomemoji.md), [RichTextMathematicalExpression](/bots/api/types/richtextmathematicalexpression.md), and arrays of them.|
|position|Integer|Approximate quote position in the original message in UTF-16 code units as specified by the sender. For quotes from rich messages, it is the position in the text formed by joining plain texts of all quotable texts of the message, separated by line feeds.|
|is_manual|True|*Optional*. *True*, if the quote was chosen manually by the message sender. Otherwise, the quote was added automatically by the server.|

<!-- hew:origin /bots/api/types/tonnft.md -->
# TonNft

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TonNft](/bots/api#tonnft).

This object represents an NFT in the TON blockchain.

|Field|Type|Description|
|-----------|
|address|String|Address of the NFT|
|collection_address|String|*Optional*. Address of the collection to which the NFT belongs; omitted if unknown|
|index|String|Index of the NFT among all NFTs from the collection as a decimal number|
|name|String|Name of the NFT|
|description|String|Description of the NFT|
|attributes|Array of [TonNftAttribute](/bots/api/types/tonnftattribute.md)|*Optional*. Attributes of the NFT|
|gift|[UniqueGift](/bots/api/types/uniquegift.md)|*Optional*. The unique gift corresponding to the NFT|

<!-- hew:origin /bots/api/types/tonnftattribute.md -->
# TonNftAttribute

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TonNftAttribute](/bots/api#tonnftattribute).

This object represents an attribute of an NFT in the TON blockchain.

|Field|Type|Description|
|-----------|
|trait_type|String|Trait type of the attribute|
|value|String|Value of the attribute|

<!-- hew:origin /bots/api/types/tonwalletcard.md -->
# TonWalletCard

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TonWalletCard](/bots/api#tonwalletcard).

This object describes a TON wallet card, which is shown on the profile page of a user to everyone.

|Field|Type|Description|
|-----------|
|address|String|Address of the wallet|
|amount|String|Balance of the wallet, in the *smallest units* of the cryptocurrency, as a decimal number|
|stickers|Array of [TonWalletCardSticker](/bots/api/types/tonwalletcardsticker.md)|Stickers placed on the card|
|background_nft_address|String|*Optional*. Address of the NFT of one of the stickers, whose colors must be used for the card background; omitted if the default background must be used|

<!-- hew:origin /bots/api/types/tonwalletcardsticker.md -->
# TonWalletCardSticker

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TonWalletCardSticker](/bots/api#tonwalletcardsticker).

This object describes a sticker on a TON wallet card.

|Field|Type|Description|
|-----------|
|position|[AreaPosition](/bots/api/types/areaposition.md)|Position of the sticker on the card|
|nft|[TonNft](/bots/api/types/tonnft.md)|The NFT shown as the sticker|

<!-- hew:origin /bots/api/types/tonwallettransfer.md -->
# TonWalletTransfer

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TonWalletTransfer](/bots/api#tonwallettransfer).

Describes a service message about a transfer with a TON wallet.

|Field|Type|Description|
|-----------|
|transaction_id|String|Unique identifier of the transaction; may be empty if the transfer hasn't been sent yet|
|peer_address|String|Address of the transfer peer in the TON blockchain|
|amount|String|The amount of transferred cryptocurrency, in the *smallest units* of the cryptocurrency, as a decimal number; negative for outgoing transfers|
|comment|String|*Optional*. Comment added to the transfer; omitted if the comment is encrypted|

<!-- hew:origin /bots/api/types/transactionpartner.md -->
# TransactionPartner

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TransactionPartner](/bots/api#transactionpartner).

This object describes the source of a transaction, or its recipient for outgoing transactions. Currently, it can be one of

* [TransactionPartnerUser](/bots/api/types/transactionpartneruser.md)
* [TransactionPartnerChat](/bots/api/types/transactionpartnerchat.md)
* [TransactionPartnerAffiliateProgram](/bots/api/types/transactionpartneraffiliateprogram.md)
* [TransactionPartnerFragment](/bots/api/types/transactionpartnerfragment.md)
* [TransactionPartnerTelegramAds](/bots/api/types/transactionpartnertelegramads.md)
* [TransactionPartnerTelegramApi](/bots/api/types/transactionpartnertelegramapi.md)
* [TransactionPartnerOther](/bots/api/types/transactionpartnerother.md)

<!-- hew:origin /bots/api/types/transactionpartneraffiliateprogram.md -->
# TransactionPartnerAffiliateProgram

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TransactionPartnerAffiliateProgram](/bots/api#transactionpartneraffiliateprogram).

Describes the affiliate program that issued the affiliate commission received via this transaction.

|Field|Type|Description|
|-----------|
|type|String|Type of the transaction partner, always "affiliate_program"|
|sponsor_user|[User](/bots/api/types/user.md)|*Optional*. Information about the bot that sponsored the affiliate program|
|commission_per_mille|Integer|The number of Telegram Stars received by the bot for each 1000 Telegram Stars received by the affiliate program sponsor from referred users|

<!-- hew:origin /bots/api/types/transactionpartnerchat.md -->
# TransactionPartnerChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TransactionPartnerChat](/bots/api#transactionpartnerchat).

Describes a transaction with a chat.

|Field|Type|Description|
|-----------|
|type|String|Type of the transaction partner, always "chat"|
|chat|[Chat](/bots/api/types/chat.md)|Information about the chat|
|gift|[Gift](/bots/api/types/gift.md)|*Optional*. The gift sent to the chat by the bot|

<!-- hew:origin /bots/api/types/transactionpartnerfragment.md -->
# TransactionPartnerFragment

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TransactionPartnerFragment](/bots/api#transactionpartnerfragment).

Describes a withdrawal transaction with Fragment.

|Field|Type|Description|
|-----------|
|type|String|Type of the transaction partner, always "fragment"|
|withdrawal_state|[RevenueWithdrawalState](/bots/api/types/revenuewithdrawalstate.md)|*Optional*. State of the transaction if the transaction is outgoing|

<!-- hew:origin /bots/api/types/transactionpartnerother.md -->
# TransactionPartnerOther

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TransactionPartnerOther](/bots/api#transactionpartnerother).

Describes a transaction with an unknown source or recipient.

|Field|Type|Description|
|-----------|
|type|String|Type of the transaction partner, always "other"|

<!-- hew:origin /bots/api/types/transactionpartnertelegramads.md -->
# TransactionPartnerTelegramAds

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TransactionPartnerTelegramAds](/bots/api#transactionpartnertelegramads).

Describes a withdrawal transaction to the Telegram Ads platform.

|Field|Type|Description|
|-----------|
|type|String|Type of the transaction partner, always "telegram_ads"|

<!-- hew:origin /bots/api/types/transactionpartnertelegramapi.md -->
# TransactionPartnerTelegramApi

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TransactionPartnerTelegramApi](/bots/api#transactionpartnertelegramapi).

Describes a transaction with payment for [paid broadcasting](/bots/api.md#paid-broadcasts).

|Field|Type|Description|
|-----------|
|type|String|Type of the transaction partner, always "telegram_api"|
|request_count|Integer|The number of successful requests that exceeded regular limits and were therefore billed|

<!-- hew:origin /bots/api/types/transactionpartneruser.md -->
# TransactionPartnerUser

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [TransactionPartnerUser](/bots/api#transactionpartneruser).

Describes a transaction with a user.

|Field|Type|Description|
|-----------|
|type|String|Type of the transaction partner, always "user"|
|transaction_type|String|Type of the transaction, currently one of "invoice_payment" for payments via invoices, "paid_media_payment" for payments for paid media, "gift_purchase" for gifts sent by the bot, "premium_purchase" for Telegram Premium subscriptions gifted by the bot, "business_account_transfer" for direct transfers from managed business accounts|
|user|[User](/bots/api/types/user.md)|Information about the user|
|affiliate|[AffiliateInfo](/bots/api/types/affiliateinfo.md)|*Optional*. Information about the affiliate that received a commission via this transaction. Can be available only for "invoice_payment" and "paid_media_payment" transactions.|
|invoice_payload|String|*Optional*. Bot-specified invoice payload. Can be available only for "invoice_payment" transactions.|
|subscription_period|Integer|*Optional*. The duration of the paid subscription. Can be available only for "invoice_payment" transactions.|
|paid_media|Array of [PaidMedia](/bots/api/types/paidmedia.md)|*Optional*. Information about the paid media bought by the user; for "paid_media_payment" transactions only|
|paid_media_payload|String|*Optional*. Bot-specified paid media payload. Can be available only for "paid_media_payment" transactions.|
|gift|[Gift](/bots/api/types/gift.md)|*Optional*. The gift sent to the user by the bot; for "gift_purchase" transactions only|
|premium_subscription_duration|Integer|*Optional*. Number of months the gifted Telegram Premium subscription will be active for; for "premium_purchase" transactions only|

<!-- hew:origin /bots/api/types/uniquegift.md -->
# UniqueGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UniqueGift](/bots/api#uniquegift).

This object describes a unique gift that was upgraded from a regular gift.

|Field|Type|Description|
|-----------|
|gift_id|String|Identifier of the regular gift from which the gift was upgraded|
|base_name|String|Human-readable name of the regular gift from which this unique gift was upgraded|
|name|String|Unique name of the gift. This name can be used in `https://t.me/nft/...` links and story areas.|
|number|Integer|Unique number of the upgraded gift among gifts upgraded from the same regular gift|
|model|[UniqueGiftModel](/bots/api/types/uniquegiftmodel.md)|Model of the gift|
|symbol|[UniqueGiftSymbol](/bots/api/types/uniquegiftsymbol.md)|Symbol of the gift|
|backdrop|[UniqueGiftBackdrop](/bots/api/types/uniquegiftbackdrop.md)|Backdrop of the gift|
|is_premium|True|*Optional*. *True*, if the original regular gift was exclusively purchasable by Telegram Premium subscribers|
|is_burned|True|*Optional*. *True*, if the gift was used to craft another gift and isn't available anymore|
|is_from_blockchain|True|*Optional*. *True*, if the gift is assigned from the TON blockchain and can't be resold or transferred in Telegram|
|colors|[UniqueGiftColors](/bots/api/types/uniquegiftcolors.md)|*Optional*. The color scheme that can be used by the gift's owner for the chat's name, replies to messages and link previews; for business account gifts and gifts that are currently on sale only|
|publisher_chat|[Chat](/bots/api/types/chat.md)|*Optional*. Information about the chat that published the gift|

<!-- hew:origin /bots/api/types/uniquegiftbackdrop.md -->
# UniqueGiftBackdrop

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UniqueGiftBackdrop](/bots/api#uniquegiftbackdrop).

This object describes the backdrop of a unique gift.

|Field|Type|Description|
|-----------|
|name|String|Name of the backdrop|
|colors|[UniqueGiftBackdropColors](/bots/api/types/uniquegiftbackdropcolors.md)|Colors of the backdrop|
|rarity_per_mille|Integer|The number of unique gifts that receive this backdrop for every 1000 gifts upgraded|

<!-- hew:origin /bots/api/types/uniquegiftbackdropcolors.md -->
# UniqueGiftBackdropColors

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UniqueGiftBackdropColors](/bots/api#uniquegiftbackdropcolors).

This object describes the colors of the backdrop of a unique gift.

|Field|Type|Description|
|-----------|
|center_color|Integer|The color in the center of the backdrop in RGB format|
|edge_color|Integer|The color on the edges of the backdrop in RGB format|
|symbol_color|Integer|The color to be applied to the symbol in RGB format|
|text_color|Integer|The color for the text on the backdrop in RGB format|

<!-- hew:origin /bots/api/types/uniquegiftcolors.md -->
# UniqueGiftColors

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UniqueGiftColors](/bots/api#uniquegiftcolors).

This object contains information about the color scheme for a user's name, message replies and link previews based on a unique gift.

|Field|Type|Description|
|-----------|
|model_custom_emoji_id|String|Custom emoji identifier of the unique gift's model|
|symbol_custom_emoji_id|String|Custom emoji identifier of the unique gift's symbol|
|light_theme_main_color|Integer|Main color used in light themes; RGB format|
|light_theme_other_colors|Array of Integer|List of 1-3 additional colors used in light themes; RGB format|
|dark_theme_main_color|Integer|Main color used in dark themes; RGB format|
|dark_theme_other_colors|Array of Integer|List of 1-3 additional colors used in dark themes; RGB format|

<!-- hew:origin /bots/api/types/uniquegiftinfo.md -->
# UniqueGiftInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UniqueGiftInfo](/bots/api#uniquegiftinfo).

Describes a service message about a unique gift that was sent or received.

|Field|Type|Description|
|-----------|
|gift|[UniqueGift](/bots/api/types/uniquegift.md)|Information about the gift|
|origin|String|Origin of the gift. Currently, either "upgrade" for gifts upgraded from regular gifts, "transfer" for gifts transferred from other users or channels, "resale" for gifts bought from other users, "gifted_upgrade" for upgrades purchased after the gift was sent, or "offer" for gifts bought or sold through gift purchase offers.|
|text|String|*Optional*. Text of the message that was added to the gift|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|*Optional*. Special entities that appear in the text|
|is_private|True|*Optional*. *True*, if the sender and gift text are shown only to the gift receiver; otherwise, everyone will be able to see them|
|last_resale_currency|String|*Optional*. For gifts bought from other users, the currency in which the payment for the gift was done. Currently, one of "XTR" for Telegram Stars or "TON" for TON grams.|
|last_resale_amount|Integer|*Optional*. For gifts bought from other users, the price paid for the gift in either Telegram Stars or nanograms|
|owned_gift_id|String|*Optional*. Unique identifier of the received gift for the bot; only present for gifts received on behalf of business accounts|
|transfer_star_count|Integer|*Optional*. Number of Telegram Stars that must be paid to transfer the gift; omitted if the bot cannot transfer the gift|
|next_transfer_date|Integer|*Optional*. Point in time (Unix timestamp) when the gift can be transferred. If it is in the past, then the gift can be transferred now.|

<!-- hew:origin /bots/api/types/uniquegiftmodel.md -->
# UniqueGiftModel

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UniqueGiftModel](/bots/api#uniquegiftmodel).

This object describes the model of a unique gift.

|Field|Type|Description|
|-----------|
|name|String|Name of the model|
|sticker|[Sticker](/bots/api/types/sticker.md)|The sticker that represents the unique gift|
|rarity_per_mille|Integer|The number of unique gifts that receive this model for every 1000 gift upgrades. Always 0 for crafted gifts.|
|rarity|String|*Optional*. Rarity of the model if it is a crafted model. Currently, can be "uncommon", "rare", "epic", or "legendary".|

<!-- hew:origin /bots/api/types/uniquegiftsymbol.md -->
# UniqueGiftSymbol

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UniqueGiftSymbol](/bots/api#uniquegiftsymbol).

This object describes the symbol shown on the pattern of a unique gift.

|Field|Type|Description|
|-----------|
|name|String|Name of the symbol|
|sticker|[Sticker](/bots/api/types/sticker.md)|The sticker that represents the unique gift|
|rarity_per_mille|Integer|The number of unique gifts that receive this symbol for every 1000 gifts upgraded|

<!-- hew:origin /bots/api/types/update.md -->
# Update

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Update](/bots/api#update).

This [object](/bots/api.md#available-types) represents an incoming update.
At most **one** of the optional fields can be present in any given update.

|Field|Type|Description|
|-----------|
|update_id|Integer|The update's unique identifier. Update identifiers start from a certain positive number and increase sequentially. This identifier becomes especially handy if you're using [webhooks](/bots/api/methods/setwebhook.md), since it allows you to ignore repeated updates or to restore the correct update sequence, should they get out of order. If there are no new updates for at least a week, then the identifier of the next update will be chosen randomly instead of sequentially.|
|message|[Message](/bots/api/types/message.md)|*Optional*. New incoming message of any kind - text, photo, sticker, etc.|
|edited_message|[Message](/bots/api/types/message.md)|*Optional*. New version of a message that is known to the bot and was edited. This update may at times be triggered by changes to message fields that are either unavailable or not actively used by your bot.|
|channel_post|[Message](/bots/api/types/message.md)|*Optional*. New incoming channel post of any kind - text, photo, sticker, etc.|
|edited_channel_post|[Message](/bots/api/types/message.md)|*Optional*. New version of a channel post that is known to the bot and was edited. This update may at times be triggered by changes to message fields that are either unavailable or not actively used by your bot.|
|business_connection|[BusinessConnection](/bots/api/types/businessconnection.md)|*Optional*. The bot was connected to or disconnected from a business account, or a user edited an existing connection with the bot|
|business_message|[Message](/bots/api/types/message.md)|*Optional*. New message from a connected business account|
|edited_business_message|[Message](/bots/api/types/message.md)|*Optional*. New version of a message from a connected business account|
|deleted_business_messages|[BusinessMessagesDeleted](/bots/api/types/businessmessagesdeleted.md)|*Optional*. Messages were deleted from a connected business account|
|guest_message|[Message](/bots/api/types/message.md)|*Optional*. New guest message. The bot can use the field *Message.guest_query_id* and the method [answerGuestQuery](/bots/api/methods/answerguestquery.md) to send a message in response.|
|message_reaction|[MessageReactionUpdated](/bots/api/types/messagereactionupdated.md)|*Optional*. A reaction to a message was changed by a user. The bot must be an administrator in the chat and must explicitly specify `"message_reaction"` in the list of *allowed_updates* to receive these updates. The update isn't received for reactions set by bots.|
|message_reaction_count|[MessageReactionCountUpdated](/bots/api/types/messagereactioncountupdated.md)|*Optional*. Reactions to a message with anonymous reactions were changed. The bot must be an administrator in the chat and must explicitly specify `"message_reaction_count"` in the list of *allowed_updates* to receive these updates. The updates are grouped and can be sent with a delay of up to a few minutes.|
|inline_query|[InlineQuery](/bots/api/types/inlinequery.md)|*Optional*. New incoming [inline](/bots/api.md#inline-mode) query|
|chosen_inline_result|[ChosenInlineResult](/bots/api/types/choseninlineresult.md)|*Optional*. The result of an [inline](/bots/api.md#inline-mode) query that was chosen by a user and sent to their chat partner. Please see our documentation on the [feedback collecting](/bots/inline.md#collecting-feedback) for details on how to enable these updates for your bot. The updates can also be enabled using the parameter *inline_feedback_share_denominator* of the method [setMySettings](/bots/api/methods/setmysettings.md).|
|callback_query|[CallbackQuery](/bots/api/types/callbackquery.md)|*Optional*. New incoming callback query|
|widget_query|[WidgetQuery](/bots/api/types/widgetquery.md)|*Optional*. New incoming query from a widget in a message sent by the bot or via the bot|
|shared_widget_query|[SharedWidgetQuery](/bots/api/types/sharedwidgetquery.md)|*Optional*. New incoming query from a forwarded message with a shared widget|
|shipping_query|[ShippingQuery](/bots/api/types/shippingquery.md)|*Optional*. New incoming shipping query. Only for invoices with flexible price.|
|pre_checkout_query|[PreCheckoutQuery](/bots/api/types/precheckoutquery.md)|*Optional*. New incoming pre-checkout query. Contains full information about checkout.|
|purchased_paid_media|[PaidMediaPurchased](/bots/api/types/paidmediapurchased.md)|*Optional*. A user purchased paid media with a non-empty payload sent by the bot in a non-channel chat|
|poll|[Poll](/bots/api/types/poll.md)|*Optional*. New poll state. Bots receive only updates about manually stopped polls and polls which are sent by the bot.|
|poll_answer|[PollAnswer](/bots/api/types/pollanswer.md)|*Optional*. A user changed their answer in a non-anonymous poll. Bots receive new votes only in polls that were sent by the bot itself.|
|my_chat_member|[ChatMemberUpdated](/bots/api/types/chatmemberupdated.md)|*Optional*. The bot's chat member status was updated in a chat. For private chats, this update is received only when the bot is blocked or unblocked by the user.|
|chat_member|[ChatMemberUpdated](/bots/api/types/chatmemberupdated.md)|*Optional*. A chat member's status was updated in a chat. The bot must be an administrator in the chat and must explicitly specify `"chat_member"` in the list of *allowed_updates* to receive these updates.|
|chat_join_request|[ChatJoinRequest](/bots/api/types/chatjoinrequest.md)|*Optional*. A request to join the chat has been sent. The bot must have the *can_invite_users* administrator right in the chat to receive these updates.|
|chat_boost|[ChatBoostUpdated](/bots/api/types/chatboostupdated.md)|*Optional*. A chat boost was added or changed. The bot must be an administrator in the chat to receive these updates.|
|removed_chat_boost|[ChatBoostRemoved](/bots/api/types/chatboostremoved.md)|*Optional*. A boost was removed from a chat. The bot must be an administrator in the chat to receive these updates.|
|managed_bot|[ManagedBotUpdated](/bots/api/types/managedbotupdated.md)|*Optional*. A new bot was created to be managed by the bot, or the token or owner of a managed bot was changed|
|subscription|[BotSubscriptionUpdated](/bots/api/types/botsubscriptionupdated.md)|*Optional*. User payment subscription has changed|
|stopped_message_generation|[MessageGenerationStopped](/bots/api/types/messagegenerationstopped.md)|*Optional*. A user asked the bot to stop the generation of a message|

<!-- hew:origin /bots/api/types/user.md -->
# User

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [User](/bots/api#user).

This object represents a Telegram user or bot.

|Field|Type|Description|
|-----------|
|id|Integer|Unique identifier for this user or bot. This number may have more than 32 significant bits and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a 64-bit integer or double-precision float type is safe for storing this identifier.|
|is_bot|Boolean|*True*, if this user is a bot|
|first_name|String|User's or bot's first name|
|last_name|String|*Optional*. User's or bot's last name|
|username|String|*Optional*. User's or bot's username|
|language_code|String|*Optional*. [IETF language tag](https://en.wikipedia.org/wiki/IETF_language_tag) of the user's language|
|is_premium|True|*Optional*. *True*, if this user is a Telegram Premium user|
|added_to_attachment_menu|True|*Optional*. *True*, if this user added the bot to the attachment menu|

<!-- hew:origin /bots/api/types/userchatboosts.md -->
# UserChatBoosts

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UserChatBoosts](/bots/api#userchatboosts).

This object represents a list of boosts added to a chat by a user.

|Field|Type|Description|
|-----------|
|boosts|Array of [ChatBoost](/bots/api/types/chatboost.md)|The list of boosts added to the chat by the user|

<!-- hew:origin /bots/api/types/userprofileaudios.md -->
# UserProfileAudios

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UserProfileAudios](/bots/api#userprofileaudios).

This object represents the audios displayed on a user's profile.

|Field|Type|Description|
|-----------|
|total_count|Integer|Total number of profile audios for the target user|
|audios|Array of [Audio](/bots/api/types/audio.md)|Requested profile audios|

<!-- hew:origin /bots/api/types/userprofilephotos.md -->
# UserProfilePhotos

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UserProfilePhotos](/bots/api#userprofilephotos).

This object represents a user's profile pictures.

|Field|Type|Description|
|-----------|
|total_count|Integer|Total number of profile pictures the target user has|
|photos|Array of Array of [PhotoSize](/bots/api/types/photosize.md)|Requested profile pictures (in up to 4 sizes each)|

<!-- hew:origin /bots/api/types/userrating.md -->
# UserRating

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UserRating](/bots/api#userrating).

This object describes the rating of a user based on their Telegram Star spending.

|Field|Type|Description|
|-----------|
|level|Integer|Current level of the user, indicating their reliability when purchasing digital goods and services. A higher level suggests a more trustworthy customer; a negative level is likely a reason for concern.|
|rating|Integer|Numerical value of the user's rating; the higher the rating, the better|
|current_level_rating|Integer|The rating value required to get the current level|
|next_level_rating|Integer|*Optional*. The rating value required to get to the next level; omitted if the maximum level was reached|

<!-- hew:origin /bots/api/types/usersshared.md -->
# UsersShared

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [UsersShared](/bots/api#usersshared).

This object contains information about the users whose identifiers were shared with the bot using a [KeyboardButtonRequestUsers](/bots/api/types/keyboardbuttonrequestusers.md) button.

|Field|Type|Description|
|-----------|
|request_id|Integer|Identifier of the request|
|users|Array of [SharedUser](/bots/api/types/shareduser.md)|Information about users shared with the bot|

<!-- hew:origin /bots/api/types/venue.md -->
# Venue

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Venue](/bots/api#venue).

This object represents a venue.

|Field|Type|Description|
|-----------|
|location|[Location](/bots/api/types/location.md)|Venue location. Can't be a live location.|
|title|String|Name of the venue|
|address|String|Address of the venue|
|foursquare_id|String|*Optional*. Foursquare identifier of the venue|
|foursquare_type|String|*Optional*. Foursquare type of the venue. (For example, "arts_entertainment/default", "arts_entertainment/aquarium" or "food/icecream".)|
|google_place_id|String|*Optional*. Google Places identifier of the venue|
|google_place_type|String|*Optional*. Google Places type of the venue. (See [supported types](https://developers.google.com/places/web-service/supported_types).)|

<!-- hew:origin /bots/api/types/video.md -->
# Video

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Video](/bots/api#video).

This object represents a video file.

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|width|Integer|Video width as defined by the sender|
|height|Integer|Video height as defined by the sender|
|duration|Integer|Duration of the video in seconds as defined by the sender|
|thumbnail|[PhotoSize](/bots/api/types/photosize.md)|*Optional*. Video thumbnail|
|cover|Array of [PhotoSize](/bots/api/types/photosize.md)|*Optional*. Available sizes of the cover of the video in the message|
|start_timestamp|Integer|*Optional*. Timestamp in seconds from which the video will play in the message|
|qualities|Array of [VideoQuality](/bots/api/types/videoquality.md)|*Optional*. List of available qualities of the video|
|file_name|String|*Optional*. Original filename as defined by the sender|
|mime_type|String|*Optional*. MIME type of the file as defined by the sender|
|file_size|Integer|*Optional*. File size in bytes. It can be bigger than 2^31 and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this value.|

<!-- hew:origin /bots/api/types/videochatended.md -->
# VideoChatEnded

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [VideoChatEnded](/bots/api#videochatended).

This object represents a service message about a video chat ended in the chat.

|Field|Type|Description|
|-----------|
|duration|Integer|Video chat duration in seconds|

<!-- hew:origin /bots/api/types/videochatparticipantsinvited.md -->
# VideoChatParticipantsInvited

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [VideoChatParticipantsInvited](/bots/api#videochatparticipantsinvited).

This object represents a service message about new members invited to a video chat.

|Field|Type|Description|
|-----------|
|users|Array of [User](/bots/api/types/user.md)|New members that were invited to the video chat|

<!-- hew:origin /bots/api/types/videochatscheduled.md -->
# VideoChatScheduled

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [VideoChatScheduled](/bots/api#videochatscheduled).

This object represents a service message about a video chat scheduled in the chat.

|Field|Type|Description|
|-----------|
|start_date|Integer|Point in time (Unix timestamp) when the video chat is supposed to be started by a chat administrator|

<!-- hew:origin /bots/api/types/videochatstarted.md -->
# VideoChatStarted

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [VideoChatStarted](/bots/api#videochatstarted).

This object represents a service message about a video chat started in the chat. Currently holds no information.

<!-- hew:origin /bots/api/types/videonote.md -->
# VideoNote

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [VideoNote](/bots/api#videonote).

This object represents a [video message](https://telegram.org/blog/video-messages-and-telescope).

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|length|Integer|Video width and height (diameter of the video message) as defined by the sender|
|duration|Integer|Duration of the video in seconds as defined by the sender|
|thumbnail|[PhotoSize](/bots/api/types/photosize.md)|*Optional*. Video thumbnail|
|file_size|Integer|*Optional*. File size in bytes|

<!-- hew:origin /bots/api/types/videoquality.md -->
# VideoQuality

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [VideoQuality](/bots/api#videoquality).

This object represents a video file of a specific quality.

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|width|Integer|Video width|
|height|Integer|Video height|
|codec|String|Codec that was used to encode the video, for example, "h264", "h265", or "av01"|
|file_size|Integer|*Optional*. File size in bytes. It can be bigger than 2^31 and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this value.|

<!-- hew:origin /bots/api/types/voice.md -->
# Voice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Voice](/bots/api#voice).

This object represents a voice note.

|Field|Type|Description|
|-----------|
|file_id|String|Identifier for this file, which can be used to download or reuse the file|
|file_unique_id|String|Unique identifier for this file, which is supposed to be the same over time and for different bots. Can't be used to download or reuse the file.|
|duration|Integer|Duration of the audio in seconds as defined by the sender|
|mime_type|String|*Optional*. MIME type of the file as defined by the sender|
|file_size|Integer|*Optional*. File size in bytes. It can be bigger than 2^31 and some programming languages may have difficulty/silent defects in interpreting it. But it has at most 52 significant bits, so a signed 64-bit integer or double-precision float type is safe for storing this value.|

<!-- hew:origin /bots/api/types/webappdata.md -->
# WebAppData

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WebAppData](/bots/api#webappdata).

Describes data sent from a [Web App](/bots/webapps.md) to the bot.

|Field|Type|Description|
|-----------|
|data|String|The data. Be aware that a bad client can send arbitrary data in this field.|
|button_text|String|Text of the *web_app* keyboard button from which the Web App was opened. Be aware that a bad client can send arbitrary data in this field.|

<!-- hew:origin /bots/api/types/webappinfo.md -->
# WebAppInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WebAppInfo](/bots/api#webappinfo).

Describes a [Web App](/bots/webapps.md).

|Field|Type|Description|
|-----------|
|url|String|An HTTPS URL of a Web App to be opened with additional data as specified in [Initializing Web Apps](/bots/webapps.md#initializing-mini-apps)|

<!-- hew:origin /bots/api/types/webhookinfo.md -->
# WebhookInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WebhookInfo](/bots/api#webhookinfo).

Describes the current status of a webhook.

|Field|Type|Description|
|-----------|
|url|String|Webhook URL, may be empty if webhook is not set up|
|has_custom_certificate|Boolean|*True*, if a custom certificate was provided for webhook certificate checks|
|pending_update_count|Integer|Number of updates awaiting delivery|
|ip_address|String|*Optional*. Currently used webhook IP address|
|last_error_date|Integer|*Optional*. Unix time for the most recent error that happened when trying to deliver an update via webhook|
|last_error_message|String|*Optional*. Error message in human-readable format for the most recent error that happened when trying to deliver an update via webhook|
|last_synchronization_error_date|Integer|*Optional*. Unix time of the most recent error that happened when trying to synchronize available updates with Telegram datacenters|
|max_connections|Integer|*Optional*. The maximum allowed number of simultaneous HTTPS connections to the webhook for update delivery|
|allowed_updates|Array of String|*Optional*. A list of update types the bot is subscribed to. Defaults to all update types except *chat_member*, *message_reaction*, and *message_reaction_count*.|

<!-- hew:origin /bots/api/types/widget.md -->
# Widget

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [Widget](/bots/api#widget).

This object describes an [HTML widget](/bots/widgets.md).

|Field|Type|Description|
|-----------|
|id|String|*Optional*. Unique identifier of the shared widget, which can be used to send the widget again using the method [sendSharedWidget](/bots/api/methods/sendsharedwidget.md); omitted if the widget isn't shared|
|width|Integer|*Optional*. Width of the widget in logical pixels; omitted if the widget must occupy the whole width of the message bubble|
|height|Integer|*Optional*. Height of the widget in logical pixels; omitted if the height of the widget isn't fixed|
|html|String|HTML code of the widget|
|public_data|String|*Optional*. Public data of the widget, which is available wherever the widget is shown. All messages with a shared widget have the same public data.|
|chat_data|String|*Optional*. Data of the widget, which is specific to the message|

<!-- hew:origin /bots/api/types/widgetquery.md -->
# WidgetQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WidgetQuery](/bots/api#widgetquery).

This object represents an incoming query from a widget in a message sent by the bot or via the bot. Use [answerWidgetQuery](/bots/api/methods/answerwidgetquery.md) to answer the query. Each user can send at most 5 queries per 5 seconds to the bot from all its widgets.

|Field|Type|Description|
|-----------|
|id|String|Unique identifier for this query|
|from|[User](/bots/api/types/user.md)|Sender|
|chat|[Chat](/bots/api/types/chat.md)|*Optional*. Chat with the message containing the widget; omitted if the widget is in an inline message|
|message_id|Integer|*Optional*. Identifier of the message containing the widget; omitted if the widget is in an inline message|
|inline_message_id|String|*Optional*. Identifier of the inline message containing the widget|
|chat_instance|String|Global identifier, uniquely corresponding to the chat to which the message with the widget was sent|
|chat_type|String|*Optional*. For widgets in inline messages, type of the chat to which the message was sent. Can be either "sender" for a private chat with the inline query sender, "private", "group", "supergroup", or "channel".|
|type|[WidgetQueryType](/bots/api/types/widgetquerytype.md)|Type of the query|
|data|String|Data of the query, 1-64 bytes|
|widget_id|String|*Optional*. Unique identifier of the shared widget, which sent the query; omitted if the widget isn't shared|

<!-- hew:origin /bots/api/types/widgetquerytype.md -->
# WidgetQueryType

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WidgetQueryType](/bots/api#widgetquerytype).

This object describes the type of a query from a widget. Currently, it can be one of

* [WidgetQueryTypeData](/bots/api/types/widgetquerytypedata.md)
* [WidgetQueryTypeSignData](/bots/api/types/widgetquerytypesigndata.md)
* [WidgetQueryTypeSentTransaction](/bots/api/types/widgetquerytypesenttransaction.md)

<!-- hew:origin /bots/api/types/widgetquerytypedata.md -->
# WidgetQueryTypeData

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WidgetQueryTypeData](/bots/api#widgetquerytypedata).

The query contains data for the bot.

|Field|Type|Description|
|-----------|
|type|String|Type of the query, always "data"|
|wallet_card|[TonWalletCard](/bots/api/types/tonwalletcard.md)|*Optional*. TON wallet card of the user who sent the query, if it was sent to the bot along with the query|

<!-- hew:origin /bots/api/types/widgetquerytypesenttransaction.md -->
# WidgetQueryTypeSentTransaction

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WidgetQueryTypeSentTransaction](/bots/api#widgetquerytypesenttransaction).

The query notifies the bot about a transaction sent from a TON wallet of the user who sent the query.

|Field|Type|Description|
|-----------|
|type|String|Type of the query, always "sent_transaction"|
|wallet|[WidgetQueryWallet](/bots/api/types/widgetquerywallet.md)|The wallet from which the transaction was sent|
|msg_hash|String|Value of *msg_hash* of the transaction|

<!-- hew:origin /bots/api/types/widgetquerytypesigndata.md -->
# WidgetQueryTypeSignData

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WidgetQueryTypeSignData](/bots/api#widgetquerytypesigndata).

The query contains data signed by a TON wallet of the user who sent the query. The data is signed for the domain `bot<bot_id>`, where `<bot_id>` is the identifier of the bot.

|Field|Type|Description|
|-----------|
|type|String|Type of the query, always "sign_data"|
|wallet|[WidgetQueryWallet](/bots/api/types/widgetquerywallet.md)|The wallet that signed the data|
|sign_data|String|JSON-serialized signed data|

<!-- hew:origin /bots/api/types/widgetquerywallet.md -->
# WidgetQueryWallet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WidgetQueryWallet](/bots/api#widgetquerywallet).

This object describes a TON wallet of the user, which is used in a query from a widget.

|Field|Type|Description|
|-----------|
|address|String|Address of the wallet|
|amount|String|Balance of the wallet, in the *smallest units* of the cryptocurrency, as a decimal number|
|public_key|String|*Optional*. Hex-encoded public key of the wallet; omitted if unknown|
|state_init|String|*Optional*. Base64-encoded serialized StateInit of the wallet contract; omitted if and only if *public_key* is omitted|

<!-- hew:origin /bots/api/types/writeaccessallowed.md -->
# WriteAccessAllowed

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [WriteAccessAllowed](/bots/api#writeaccessallowed).

This object represents a service message about a user allowing a bot to write messages after adding it to the attachment menu, launching a Web App from a link, or accepting an explicit request from a Web App sent by the method [requestWriteAccess](/bots/webapps.md#initializing-mini-apps), or about a user being invited to the private chat with the bot by the owner of the bot.

|Field|Type|Description|
|-----------|
|from_request|Boolean|*Optional*. *True*, if the access was granted after the user accepted an explicit request from a Web App sent by the method [requestWriteAccess](/bots/webapps.md#initializing-mini-apps)|
|web_app_name|String|*Optional*. Name of the Web App, if the access was granted when the Web App was launched from a link|
|from_attachment_menu|Boolean|*Optional*. *True*, if the access was granted when the bot was added to the attachment or side menu|
|inviter|[User](/bots/api/types/user.md)|*Optional*. The owner of the bot, if the access was granted when the owner invited the user to the private chat with the bot. Bot owners can invite up to 10 users at once by pressing the link `https://t.me/botinvite/<bot_username>`.|

<!-- hew:origin /bots/api/methods/addstickertoset.md -->
# addStickerToSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [addStickerToSet](/bots/api#addstickertoset).

Use this method to add a new sticker to a set created by the bot. Emoji sticker sets can have up to 200 stickers. Other sticker sets can have up to 120 stickers. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier of sticker set owner|
|name|String|Yes|Sticker set name|
|sticker|[InputSticker](/bots/api/types/inputsticker.md)|Yes|A JSON-serialized object with information about the added sticker. If exactly the same sticker had already been added to the set, then the set isn't changed.|

<!-- hew:origin /bots/api/methods/answercallbackquery.md -->
# answerCallbackQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [answerCallbackQuery](/bots/api#answercallbackquery).

Use this method to send answers to callback queries sent from [inline keyboards](/bots/features.md#inline-keyboards) or [rich messages](/bots/api/types/richmessage.md). The answer will be displayed to the user as a notification at the top of the chat screen or as an alert. On success, *True* is returned.

> Alternatively, the user can be redirected to the specified Game URL. For this option to work, you must first create a game for your bot via [@BotFather](https://t.me/botfather) and accept the terms. Otherwise, you may use links like `t.me/your_bot?start=XXXX` that open your bot with a parameter.

|Parameter|Type|Required|Description|
|-----------|
|callback_query_id|String|Yes|Unique identifier for the query to be answered|
|text|String|Optional|Text of the notification. If not specified, nothing will be shown to the user, 0-200 characters.|
|show_alert|Boolean|Optional|If *True*, an alert will be shown by the client instead of a notification at the top of the chat screen. Defaults to *False*.|
|url|String|Optional|URL that will be opened by the user's client. If you have created a [Game](/bots/api/types/game.md) and accepted the conditions via [@BotFather](https://t.me/botfather), specify the URL that opens your game - note that this will only work if the query comes from a [*callback_game*](/bots/api/types/inlinekeyboardbutton.md) button.\
\
Otherwise, you may use links like `t.me/your_bot?start=XXXX` that open your bot with a parameter.|
|cache_time|Integer|Optional|The maximum amount of time in seconds that the result of the callback query may be cached client-side. Defaults to 0.|

<!-- hew:origin /bots/api/methods/answerchatjoinrequestquery.md -->
# answerChatJoinRequestQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [answerChatJoinRequestQuery](/bots/api#answerchatjoinrequestquery).

Use this method to process a received chat join request query. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_join_request_query_id|String|Yes|Unique identifier of the join request query|
|result|String|Yes|Result of the query. Must be either "approve" to allow the user to join the chat, "decline" to disallow the user to join the chat, or "queue" to leave the decision to other administrators.|

<!-- hew:origin /bots/api/methods/answerguestquery.md -->
# answerGuestQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [answerGuestQuery](/bots/api#answerguestquery).

Use this method to reply to a received guest message. On success, a [SentGuestMessage](/bots/api/types/sentguestmessage.md) object is returned.

|Parameter|Type|Required|Description|
|-----------|
|guest_query_id|String|Yes|Unique identifier for the query to be answered|
|result|[InlineQueryResult](/bots/api/types/inlinequeryresult.md)|Yes|A JSON-serialized object describing the message to be sent|

<!-- hew:origin /bots/api/methods/answerinlinequery.md -->
# answerInlineQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [answerInlineQuery](/bots/api#answerinlinequery).

Use this method to send answers to an inline query. On success, *True* is returned.
No more than **50** results per query are allowed.

|Parameter|Type|Required|Description|
|-----------|
|inline_query_id|String|Yes|Unique identifier for the answered query|
|results|Array of [InlineQueryResult](/bots/api/types/inlinequeryresult.md)|Yes|A JSON-serialized Array of results for the inline query|
|cache_time|Integer|Optional|The maximum amount of time in seconds that the result of the inline query may be cached on the server. Defaults to 300.|
|is_personal|Boolean|Optional|Pass *True* if results may be cached on the server side only for the user that sent the query. By default, results may be returned to any user who sends the same query.|
|next_offset|String|Optional|Pass the offset that a client should send in the next query with the same text to receive more results. Pass an empty string if there are no more results or if you don't support pagination. Offset length can't exceed 64 bytes.|
|button|[InlineQueryResultsButton](/bots/api/types/inlinequeryresultsbutton.md)|Optional|A JSON-serialized object describing a button to be shown above inline query results|

<!-- hew:origin /bots/api/methods/answerprecheckoutquery.md -->
# answerPreCheckoutQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [answerPreCheckoutQuery](/bots/api#answerprecheckoutquery).

Once the user has confirmed their payment and shipping details, the Bot API sends the final confirmation in the form of an [Update](/bots/api/types/update.md) with the field *pre_checkout_query*. Use this method to respond to such pre-checkout queries. On success, *True* is returned. **Note:** The Bot API must receive an answer within 10 seconds after the pre-checkout query was sent.

|Parameter|Type|Required|Description|
|-----------|
|pre_checkout_query_id|String|Yes|Unique identifier for the query to be answered|
|ok|Boolean|Yes|Specify *True* if everything is alright (goods are available, etc.) and the bot is ready to proceed with the order. Use *False* if there are any problems.|
|error_message|String|Optional|Required if *ok* is *False*. Error message in human-readable form that explains the reason for failure to proceed with the checkout (e.g. "Sorry, somebody just bought the last of our amazing black T-shirts while you were busy filling out your payment details. Please choose a different color or garment!"). Telegram will display this message to the user.|

<!-- hew:origin /bots/api/methods/answershippingquery.md -->
# answerShippingQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [answerShippingQuery](/bots/api#answershippingquery).

If you sent an invoice requesting a shipping address and the parameter *is_flexible* was specified, the Bot API will send an [Update](/bots/api/types/update.md) with a *shipping_query* field to the bot. Use this method to reply to shipping queries. On success, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|shipping_query_id|String|Yes|Unique identifier for the query to be answered|
|ok|Boolean|Yes|Pass *True* if delivery to the specified address is possible and *False* if there are any problems (for example, if delivery to the specified address is not possible)|
|shipping_options|Array of [ShippingOption](/bots/api/types/shippingoption.md)|Optional|Required if *ok* is *True*. A JSON-serialized Array of available shipping options.|
|error_message|String|Optional|Required if *ok* is *False*. Error message in human-readable form that explains why it is impossible to complete the order (e.g. "Sorry, delivery to your desired address is unavailable"). Telegram will display this message to the user.|

<!-- hew:origin /bots/api/methods/answerwebappquery.md -->
# answerWebAppQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [answerWebAppQuery](/bots/api#answerwebappquery).

Use this method to set the result of an interaction with a [Web App](/bots/webapps.md) and send a corresponding message on behalf of the user to the chat from which the query originated. On success, a [SentWebAppMessage](/bots/api/types/sentwebappmessage.md) object is returned.

|Parameter|Type|Required|Description|
|-----------|
|web_app_query_id|String|Yes|Unique identifier for the query to be answered|
|result|[InlineQueryResult](/bots/api/types/inlinequeryresult.md)|Yes|A JSON-serialized object describing the message to be sent|

<!-- hew:origin /bots/api/methods/answerwidgetquery.md -->
# answerWidgetQuery

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [answerWidgetQuery](/bots/api#answerwidgetquery).

Use this method to send an answer to a query from a widget. The query must be answered within 15 seconds. The answer is received only by the widget that sent the query and doesn't change data of the widget; use [editMessageWidgetData](/bots/api/methods/editmessagewidgetdata.md) or [editSharedWidgetData](/bots/api/methods/editsharedwidgetdata.md) to change it. On success, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|widget_query_id|String|Yes|Unique identifier for the query to be answered|
|data|String|Optional|Data to be returned to the widget, 0-1024 bytes|

<!-- hew:origin /bots/api/methods/approvechatjoinrequest.md -->
# approveChatJoinRequest

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [approveChatJoinRequest](/bots/api#approvechatjoinrequest).

Use this method to approve a chat join request. The bot must be an administrator in the chat for this to work and must have the *can_invite_users* administrator right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|

<!-- hew:origin /bots/api/methods/approvesuggestedpost.md -->
# approveSuggestedPost

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [approveSuggestedPost](/bots/api#approvesuggestedpost).

Use this method to approve a suggested post in a direct messages chat. The bot must have the 'can_post_messages' administrator right in the corresponding channel chat. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer|Yes|Unique identifier for the target direct messages chat|
|message_id|Integer|Yes|Identifier of a suggested post message to approve|
|send_date|Integer|Optional|Point in time (Unix timestamp) when the post is expected to be published; omit if the date has already been specified when the suggested post was created. If specified, then the date must not be more than 2678400 seconds (30 days) in the future.|

<!-- hew:origin /bots/api/methods/banchatmember.md -->
# banChatMember

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [banChatMember](/bots/api#banchatmember).

Use this method to ban a user in a group, a supergroup or a channel. In the case of supergroups and channels, the user will not be able to return to the chat on their own using invite links, etc., unless [unbanned](/bots/api/methods/unbanchatmember.md) first. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target group or username of the target supergroup or channel in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|
|until_date|Integer|Optional|Date when the user will be unbanned; Unix time. If the user is banned for more than 366 days or less than 30 seconds from the current time, they are considered to be banned forever. Applied for supergroups and channels only.|
|revoke_messages|Boolean|Optional|Pass *True* to delete all messages from the chat for the user that is being removed. If *False*, the user will be able to see messages in the group that were sent before the user was removed. Always *True* for supergroups and channels.|

<!-- hew:origin /bots/api/methods/banchatsenderchat.md -->
# banChatSenderChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [banChatSenderChat](/bots/api#banchatsenderchat).

Use this method to ban a channel chat in a supergroup or a channel. Until the chat is [unbanned](/bots/api/methods/unbanchatsenderchat.md), the owner of the banned chat won't be able to send messages on behalf of **any of their channels**. The bot must be an administrator in the supergroup or channel for this to work and must have the appropriate administrator rights. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|sender_chat_id|Integer|Yes|Unique identifier of the target sender chat|

<!-- hew:origin /bots/api/methods/close.md -->
# close

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [close](/bots/api#close).

Use this method to close the bot instance before moving it from one local server to another. You need to delete the webhook before calling this method to ensure that the bot isn't launched again after server restart. The method will return error 429 in the first 10 minutes after the bot is launched. Returns *True* on success. Requires no parameters.

<!-- hew:origin /bots/api/methods/closeforumtopic.md -->
# closeForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [closeForumTopic](/bots/api#closeforumtopic).

Use this method to close an open topic in a forum supergroup chat. The bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right, unless it is the creator of the topic. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|message_thread_id|Integer|Yes|Unique identifier for the target message thread of the forum topic|

<!-- hew:origin /bots/api/methods/closegeneralforumtopic.md -->
# closeGeneralForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [closeGeneralForumTopic](/bots/api#closegeneralforumtopic).

Use this method to close an open 'General' topic in a forum supergroup chat. The bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|

<!-- hew:origin /bots/api/methods/convertgifttostars.md -->
# convertGiftToStars

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [convertGiftToStars](/bots/api#convertgifttostars).

Converts a given regular gift to Telegram Stars. Requires the *can_convert_gifts_to_stars* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|owned_gift_id|String|Yes|Unique identifier of the regular gift that should be converted to Telegram Stars|

<!-- hew:origin /bots/api/methods/copymessage.md -->
# copyMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [copyMessage](/bots/api#copymessage).

Use this method to copy messages of any kind. Service messages, paid media messages, giveaway messages, giveaway winners messages, invoice messages, and widget messages can't be copied. A quiz [poll](/bots/api/types/poll.md) can be copied only if the value of the field *correct_option_ids* is known to the bot. The method is analogous to the method [forwardMessage](/bots/api/methods/forwardmessage.md), but the copied message doesn't have a link to the original message. Returns the [MessageId](/bots/api/types/messageid.md) of the sent message on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|from_chat_id|Integer or String|Yes|Unique identifier for the chat where the original message was sent (or username of the target bot, supergroup, or channel in the format `@username`)|
|message_id|Integer|Yes|Message identifier in the chat specified in *from_chat_id*|
|video_start_timestamp|Integer|Optional|New start timestamp for the copied video in the message|
|caption|String|Optional|New caption for media, 0-1024 characters after entities parsing. If not specified, the original caption is kept.|
|parse_mode|String|Optional|Mode for parsing entities in the new caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the new caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the message media. Ignored if a new caption isn't specified.|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; only available when copying to private chats|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/copymessages.md -->
# copyMessages

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [copyMessages](/bots/api#copymessages).

Use this method to copy messages of any kind. If some of the specified messages can't be found or copied, they are skipped. Service messages, paid media messages, giveaway messages, giveaway winners messages, invoice messages, and widget messages can't be copied. A quiz [poll](/bots/api/types/poll.md) can be copied only if the value of the field *correct_option_ids* is known to the bot. The method is analogous to the method [forwardMessages](/bots/api/methods/forwardmessages.md), but the copied messages don't have a link to the original message. Album grouping is kept for copied messages. On success, an Array of [MessageId](/bots/api/types/messageid.md) of the sent messages is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the messages will be sent; required if the messages are sent to a direct messages chat|
|from_chat_id|Integer or String|Yes|Unique identifier for the chat where the original messages were sent (or username of the target bot, supergroup, or channel in the format `@username`)|
|message_ids|Array of Integer|Yes|A JSON-serialized list of 1-100 identifiers of messages in the chat *from_chat_id* to copy. The identifiers must be specified in a strictly increasing order.|
|disable_notification|Boolean|Optional|Sends the messages [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent messages from forwarding and saving|
|remove_caption|Boolean|Optional|Pass *True* to copy the messages without their captions|

<!-- hew:origin /bots/api/methods/createchatinvitelink.md -->
# createChatInviteLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [createChatInviteLink](/bots/api#createchatinvitelink).

Use this method to create an additional invite link for a chat. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. The link can be revoked using the method [revokeChatInviteLink](/bots/api/methods/revokechatinvitelink.md). Returns the new invite link as a [ChatInviteLink](/bots/api/types/chatinvitelink.md) object.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|name|String|Optional|Invite link name; 0-32 characters|
|expire_date|Integer|Optional|Point in time (Unix timestamp) when the link will expire|
|member_limit|Integer|Optional|The maximum number of users that can be members of the chat simultaneously after joining the chat via this invite link; 1-99999|
|creates_join_request|Boolean|Optional|*True*, if users joining the chat via the link need to be approved by chat administrators. If *True*, *member_limit* can't be specified.|

<!-- hew:origin /bots/api/methods/createchatsubscriptioninvitelink.md -->
# createChatSubscriptionInviteLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [createChatSubscriptionInviteLink](/bots/api#createchatsubscriptioninvitelink).

Use this method to create a [subscription invite link](https://telegram.org/blog/superchannels-star-reactions-subscriptions#star-subscriptions) for a channel chat. The bot must have the *can_invite_users* administrator right. The link can be edited using the method [editChatSubscriptionInviteLink](/bots/api/methods/editchatsubscriptioninvitelink.md) or revoked using the method [revokeChatInviteLink](/bots/api/methods/revokechatinvitelink.md). Returns the new invite link as a [ChatInviteLink](/bots/api/types/chatinvitelink.md) object.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target channel chat or username of the target channel in the format `@username`|
|name|String|Optional|Invite link name; 0-32 characters|
|subscription_period|Integer|Yes|The number of seconds the subscription will be active for before the next payment. Currently, it must always be 2592000 (30 days).|
|subscription_price|Integer|Yes|The amount of Telegram Stars a user must pay initially and after each subsequent subscription period to be a member of the chat; 1-10000|

<!-- hew:origin /bots/api/methods/createforumtopic.md -->
# createForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [createForumTopic](/bots/api#createforumtopic).

Use this method to create a topic in a forum supergroup chat or a private chat with a user. In the case of a supergroup chat the bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right. In the case of a private chat, a link to the topic can be created in the format `https://t.me/<bot_username>/<message_thread_id>`; the link opens the topic only for the user. Returns information about the created topic as a [ForumTopic](/bots/api/types/forumtopic.md) object.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|name|String|Yes|Topic name, 1-128 characters|
|icon_color|Integer|Optional|Color of the topic icon in RGB format. Currently, must be one of 7322096 (0x6FB9F0), 16766590 (0xFFD67E), 13338331 (0xCB86DB), 9367192 (0x8EEE98), 16749490 (0xFF93B2), or 16478047 (0xFB6F5F).|
|icon_custom_emoji_id|String|Optional|Unique identifier of the custom emoji shown as the topic icon. Use [getForumTopicIconStickers](/bots/api/methods/getforumtopiciconstickers.md) to get all allowed custom emoji identifiers.|

<!-- hew:origin /bots/api/methods/createinvoicelink.md -->
# createInvoiceLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [createInvoiceLink](/bots/api#createinvoicelink).

Use this method to create a link for an invoice. Returns the created invoice link as *String* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the link will be created. For payments in [Telegram Stars](https://t.me/BotNews/90) only.|
|title|String|Yes|Product name, 1-32 characters|
|description|String|Yes|Product description, 1-255 characters|
|payload|String|Yes|Bot-defined invoice payload, 1-128 bytes. This will not be displayed to the user; use it for your internal processes.|
|provider_token|String|Optional|Payment provider token, obtained via [@BotFather](https://t.me/botfather). Pass an empty string for payments in [Telegram Stars](https://t.me/BotNews/90).|
|currency|String|Yes|Three-letter ISO 4217 currency code, see [more on currencies](/bots/payments.md#supported-currencies). Pass "XTR" for payments in [Telegram Stars](https://t.me/BotNews/90).|
|prices|Array of [LabeledPrice](/bots/api/types/labeledprice.md)|Yes|Price breakdown, a JSON-serialized list of components (e.g. product price, tax, discount, delivery cost, delivery tax, bonus, etc.). Must contain exactly one item for payments in [Telegram Stars](https://t.me/BotNews/90).|
|subscription_period|Integer|Optional|The number of seconds the subscription will be active for before the next payment. The currency must be set to "XTR" (Telegram Stars) if the parameter is used. Currently, it must always be 2592000 (30 days) if specified. Any number of subscriptions can be active for a given bot at the same time, including multiple concurrent subscriptions from the same user. Subscription price must not exceed 10000 Telegram Stars.|
|max_tip_amount|Integer|Optional|The maximum accepted amount for tips in the *smallest units* of the currency (integer, **not** float/double). For example, for a maximum tip of `US$ 1.45` pass `max_tip_amount = 145`. See the *exp* parameter in [currencies.json](/bots/payments/currencies.json); it shows the number of digits past the decimal point for each currency (2 for the majority of currencies). Defaults to 0. Not supported for payments in [Telegram Stars](https://t.me/BotNews/90).|
|suggested_tip_amounts|Array of Integer|Optional|A JSON-serialized Array of suggested amounts of tips in the *smallest units* of the currency (integer, **not** float/double). At most 4 suggested tip amounts can be specified. The suggested tip amounts must be positive, passed in a strictly increasing order and must not exceed *max_tip_amount*.|
|provider_data|String|Optional|JSON-serialized data about the invoice, which will be shared with the payment provider. A detailed description of the required fields should be provided by the payment provider.|
|photo_url|String|Optional|URL of the product photo for the invoice. Can be a photo of the goods or a marketing image for a service.|
|photo_size|Integer|Optional|Photo size in bytes|
|photo_width|Integer|Optional|Photo width|
|photo_height|Integer|Optional|Photo height|
|need_name|Boolean|Optional|Pass *True* if you require the user's full name to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_phone_number|Boolean|Optional|Pass *True* if you require the user's phone number to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_email|Boolean|Optional|Pass *True* if you require the user's email address to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_shipping_address|Boolean|Optional|Pass *True* if you require the user's shipping address to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|send_phone_number_to_provider|Boolean|Optional|Pass *True* if the user's phone number should be sent to the provider. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|send_email_to_provider|Boolean|Optional|Pass *True* if the user's email address should be sent to the provider. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|is_flexible|Boolean|Optional|Pass *True* if the final price depends on the shipping method. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|

<!-- hew:origin /bots/api/methods/createnewstickerset.md -->
# createNewStickerSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [createNewStickerSet](/bots/api#createnewstickerset).

Use this method to create a new sticker set owned by a user. The bot will be able to edit the sticker set thus created. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier of created sticker set owner|
|name|String|Yes|Short name of sticker set, to be used in `t.me/addstickers/` URLs (e.g., *animals*). Can contain only English letters, digits and underscores. Must begin with a letter, can't contain consecutive underscores and must end in `"_by_<bot_username>"`. `<bot_username>` is case insensitive. 1-64 characters.|
|title|String|Yes|Sticker set title, 1-64 characters|
|stickers|Array of [InputSticker](/bots/api/types/inputsticker.md)|Yes|A JSON-serialized list of 1-50 initial stickers to be added to the sticker set|
|sticker_type|String|Optional|Type of stickers in the set, pass "regular", "mask", or "custom_emoji". By default, a regular sticker set is created.|
|needs_repainting|Boolean|Optional|Pass *True* if stickers in the sticker set must be repainted to the color of text when used in messages, the accent color if used as emoji status, white on chat photos, or another appropriate color based on context; for custom emoji sticker sets only|

<!-- hew:origin /bots/api/methods/declinechatjoinrequest.md -->
# declineChatJoinRequest

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [declineChatJoinRequest](/bots/api#declinechatjoinrequest).

Use this method to decline a chat join request. The bot must be an administrator in the chat for this to work and must have the *can_invite_users* administrator right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|

<!-- hew:origin /bots/api/methods/declinesuggestedpost.md -->
# declineSuggestedPost

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [declineSuggestedPost](/bots/api#declinesuggestedpost).

Use this method to decline a suggested post in a direct messages chat. The bot must have the 'can_manage_direct_messages' administrator right in the corresponding channel chat. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer|Yes|Unique identifier for the target direct messages chat|
|message_id|Integer|Yes|Identifier of a suggested post message to decline|
|comment|String|Optional|Comment for the creator of the suggested post; 0-128 characters|

<!-- hew:origin /bots/api/methods/deleteallmessagereactions.md -->
# deleteAllMessageReactions

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteAllMessageReactions](/bots/api#deleteallmessagereactions).

Use this method to remove up to 10000 recent reactions in a group or a supergroup chat added by a given user or chat. The bot must have the 'can_delete_messages' administrator right in the chat. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|user_id|Integer|Optional|Identifier of the user whose reactions will be removed, if the reactions were added by a user|
|actor_chat_id|Integer|Optional|Identifier of the chat whose reactions will be removed, if the reactions were added by a chat|

<!-- hew:origin /bots/api/methods/deletebusinessaccountgift.md -->
# deleteBusinessAccountGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteBusinessAccountGift](/bots/api#deletebusinessaccountgift).

Deletes a regular gift owned by a managed business account without receiving Telegram Stars for it. Requires the *can_convert_gifts_to_stars* business bot right. The gift can be deleted only if it isn't limited (the field *total_count* of the [Gift](/bots/api/types/gift.md) is omitted) and wasn't refunded. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|owned_gift_id|String|Yes|Unique identifier of the regular gift that should be deleted|

<!-- hew:origin /bots/api/methods/deletebusinessmessages.md -->
# deleteBusinessMessages

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteBusinessMessages](/bots/api#deletebusinessmessages).

Deletes messages on behalf of a business account. Requires the *can_delete_sent_messages* business bot right to delete messages sent by the bot itself, or the *can_delete_all_messages* business bot right to delete any message. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection on behalf of which to delete the messages|
|message_ids|Array of Integer|Yes|A JSON-serialized list of 1-100 identifiers of messages to delete. All messages must be from the same chat. See [deleteMessage](/bots/api/methods/deletemessage.md) for limitations on which messages can be deleted.|

<!-- hew:origin /bots/api/methods/deletechatphoto.md -->
# deleteChatPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteChatPhoto](/bots/api#deletechatphoto).

Use this method to delete a chat photo. Photos can't be changed for private chats. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|

<!-- hew:origin /bots/api/methods/deletechatstickerset.md -->
# deleteChatStickerSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteChatStickerSet](/bots/api#deletechatstickerset).

Use this method to delete a group sticker set from a supergroup. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Use the field *can_set_sticker_set* optionally returned in [getChat](/bots/api/methods/getchat.md) requests to check if the bot can use this method. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|

<!-- hew:origin /bots/api/methods/deleteephemeralmessage.md -->
# deleteEphemeralMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteEphemeralMessage](/bots/api#deleteephemeralmessage).

Use this method to delete an ephemeral message. Note that it is not guaranteed that the user will receive the message deletion event, especially if they are offline. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|receiver_user_id|Integer|Yes|Identifier of the user who received the message|
|ephemeral_message_id|Integer|Yes|Identifier of the ephemeral message to delete|

<!-- hew:origin /bots/api/methods/deleteforumtopic.md -->
# deleteForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteForumTopic](/bots/api#deleteforumtopic).

Use this method to delete a forum topic along with all its messages in a forum supergroup chat or a private chat with a user. In the case of a supergroup chat the bot must be an administrator in the chat for this to work and must have the *can_delete_messages* administrator right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|message_thread_id|Integer|Yes|Unique identifier for the target message thread of the forum topic|

<!-- hew:origin /bots/api/methods/deletemessage.md -->
# deleteMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteMessage](/bots/api#deletemessage).

Use this method to delete a message, including service messages, with the following limitations:
- A message can only be deleted if it was sent less than 48 hours ago.
- Service messages about a supergroup, channel, or forum topic creation can't be deleted.
- A dice message in a private chat can only be deleted if it was sent more than 24 hours ago.
- Bots can delete outgoing messages in private chats, groups, and supergroups.
- Bots can delete incoming messages in private chats.
- Bots granted *can_post_messages* permissions can delete outgoing messages in channels.
- If the bot is an administrator of a group, it can delete any message there.
- If the bot has the *can_delete_messages* administrator right in a supergroup or a channel, it can delete any message there.
- If the bot has the *can_manage_direct_messages* administrator right in a channel, it can delete any message in the corresponding direct messages chat.
Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_id|Integer|Yes|Identifier of the message to delete|

<!-- hew:origin /bots/api/methods/deletemessagereaction.md -->
# deleteMessageReaction

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteMessageReaction](/bots/api#deletemessagereaction).

Use this method to remove a reaction from a message in a group or a supergroup chat. The bot must have the 'can_delete_messages' administrator right in the chat. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|message_id|Integer|Yes|Identifier of the target message|
|user_id|Integer|Optional|Identifier of the user whose reaction will be removed, if the reaction was added by a user|
|actor_chat_id|Integer|Optional|Identifier of the chat whose reaction will be removed, if the reaction was added by a chat|

<!-- hew:origin /bots/api/methods/deletemessages.md -->
# deleteMessages

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteMessages](/bots/api#deletemessages).

Use this method to delete multiple messages simultaneously. If some of the specified messages can't be found, they are skipped. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_ids|Array of Integer|Yes|A JSON-serialized list of 1-100 identifiers of messages to delete. See [deleteMessage](/bots/api/methods/deletemessage.md) for limitations on which messages can be deleted.|

<!-- hew:origin /bots/api/methods/deletemycommands.md -->
# deleteMyCommands

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteMyCommands](/bots/api#deletemycommands).

Use this method to delete the list of the bot's commands for the given scope and user language. After deletion, [higher level commands](/bots/api.md#determining-list-of-commands) will be shown to affected users. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|scope|[BotCommandScope](/bots/api/types/botcommandscope.md)|Optional|A JSON-serialized object, describing scope of users for which the commands are relevant. Defaults to [BotCommandScopeDefault](/bots/api/types/botcommandscopedefault.md).|
|language_code|String|Optional|A two-letter ISO 639-1 language code. If empty, commands will be applied to all users from the given scope, for whose language there are no dedicated commands.|

<!-- hew:origin /bots/api/methods/deletestickerfromset.md -->
# deleteStickerFromSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteStickerFromSet](/bots/api#deletestickerfromset).

Use this method to delete a sticker from a set created by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|sticker|String|Yes|File identifier of the sticker|

<!-- hew:origin /bots/api/methods/deletestickerset.md -->
# deleteStickerSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteStickerSet](/bots/api#deletestickerset).

Use this method to delete a sticker set that was created by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|name|String|Yes|Sticker set name|

<!-- hew:origin /bots/api/methods/deletestory.md -->
# deleteStory

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteStory](/bots/api#deletestory).

Deletes a story previously posted by the bot on behalf of a managed business account. Requires the *can_manage_stories* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|story_id|Integer|Yes|Unique identifier of the story to delete|

<!-- hew:origin /bots/api/methods/deletewebhook.md -->
# deleteWebhook

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [deleteWebhook](/bots/api#deletewebhook).

Use this method to remove webhook integration if you decide to switch back to [getUpdates](/bots/api/methods/getupdates.md). Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|drop_pending_updates|Boolean|Optional|Pass *True* to drop all pending updates|

<!-- hew:origin /bots/api/methods/editchatinvitelink.md -->
# editChatInviteLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editChatInviteLink](/bots/api#editchatinvitelink).

Use this method to edit a non-primary invite link created by the bot. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Returns the edited invite link as a [ChatInviteLink](/bots/api/types/chatinvitelink.md) object.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|invite_link|String|Yes|The invite link to edit|
|name|String|Optional|Invite link name; 0-32 characters|
|expire_date|Integer|Optional|Point in time (Unix timestamp) when the link will expire|
|member_limit|Integer|Optional|The maximum number of users that can be members of the chat simultaneously after joining the chat via this invite link; 1-99999|
|creates_join_request|Boolean|Optional|*True*, if users joining the chat via the link need to be approved by chat administrators. If *True*, *member_limit* can't be specified.|

<!-- hew:origin /bots/api/methods/editchatsubscriptioninvitelink.md -->
# editChatSubscriptionInviteLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editChatSubscriptionInviteLink](/bots/api#editchatsubscriptioninvitelink).

Use this method to edit a subscription invite link created by the bot. The bot must have the *can_invite_users* administrator right. Returns the edited invite link as a [ChatInviteLink](/bots/api/types/chatinvitelink.md) object.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|invite_link|String|Yes|The invite link to edit|
|name|String|Optional|Invite link name; 0-32 characters|

<!-- hew:origin /bots/api/methods/editephemeralmessagecaption.md -->
# editEphemeralMessageCaption

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editEphemeralMessageCaption](/bots/api#editephemeralmessagecaption).

Use this method to edit the caption of an ephemeral message. Note that it is not guaranteed that the user will receive the message edit event, especially if they are offline. On success, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|receiver_user_id|Integer|Yes|Identifier of the user who received the message|
|ephemeral_message_id|Integer|Yes|Identifier of the ephemeral message to edit|
|caption|String|Optional|New caption of the message, 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the message caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the message media. Supported only for animation, live photo, photo and video messages.|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editephemeralmessagemedia.md -->
# editEphemeralMessageMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editEphemeralMessageMedia](/bots/api#editephemeralmessagemedia).

Use this method to edit the media of an ephemeral message. Note that it is not guaranteed that the user will receive the message edit event, especially if they are offline. On success, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|receiver_user_id|Integer|Yes|Identifier of the user who received the message|
|ephemeral_message_id|Integer|Yes|Identifier of the ephemeral message to edit|
|media|[InputMedia](/bots/api/types/inputmedia.md)|Yes|A JSON-serialized object for the new media content of the message|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editephemeralmessagereplymarkup.md -->
# editEphemeralMessageReplyMarkup

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editEphemeralMessageReplyMarkup](/bots/api#editephemeralmessagereplymarkup).

Use this method to edit only the reply markup of an ephemeral message. Note that it is not guaranteed that the user will receive the message edit event, especially if they are offline. On success, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|receiver_user_id|Integer|Yes|Identifier of the user who received the message|
|ephemeral_message_id|Integer|Yes|Identifier of the ephemeral message to edit|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editephemeralmessagetext.md -->
# editEphemeralMessageText

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editEphemeralMessageText](/bots/api#editephemeralmessagetext).

Use this method to edit an ephemeral text or rich message. Note that it is not guaranteed that the user will receive the message edit event, especially if they are offline. On success, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|receiver_user_id|Integer|Yes|Identifier of the user who received the message|
|ephemeral_message_id|Integer|Yes|Identifier of the ephemeral message to edit|
|text|String|Optional|New text of the message, 1-4096 characters after entity parsing; required if *rich_message* isn't specified|
|parse_mode|String|Optional|Mode for parsing entities in the message text. See [formatting options](/bots/api/formatting.md) for more details.|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in message text, which can be specified instead of *parse_mode*|
|rich_message|[InputRichMessage](/bots/api/types/inputrichmessage.md)|Optional|New rich content of the message; required if *text* isn't specified|
|link_preview_options|[LinkPreviewOptions](/bots/api/types/linkpreviewoptions.md)|Optional|Link preview generation options for the message|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editforumtopic.md -->
# editForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editForumTopic](/bots/api#editforumtopic).

Use this method to edit the name and icon of a topic in a forum supergroup chat or a private chat with a user. In the case of a supergroup chat the bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right, unless it is the creator of the topic. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|message_thread_id|Integer|Yes|Unique identifier for the target message thread of the forum topic|
|name|String|Optional|New topic name, 0-128 characters. If not specified or empty, the current name of the topic will be kept.|
|icon_custom_emoji_id|String|Optional|New unique identifier of the custom emoji shown as the topic icon. Use [getForumTopicIconStickers](/bots/api/methods/getforumtopiciconstickers.md) to get all allowed custom emoji identifiers. Pass an empty string to remove the icon. If not specified, the current icon will be kept.|

<!-- hew:origin /bots/api/methods/editgeneralforumtopic.md -->
# editGeneralForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editGeneralForumTopic](/bots/api#editgeneralforumtopic).

Use this method to edit the name of the 'General' topic in a forum supergroup chat. The bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|name|String|Yes|New topic name, 1-128 characters|

<!-- hew:origin /bots/api/methods/editmessagecaption.md -->
# editMessageCaption

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editMessageCaption](/bots/api#editmessagecaption).

Use this method to edit captions of messages. On success, if the edited message is not an inline message, the edited [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned. Note that business messages that were not sent by the bot and do not contain an inline keyboard can only be edited within **48 hours** from the time they were sent.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message to be edited was sent|
|chat_id|Integer or String|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the message to edit.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|
|caption|String|Optional|New caption of the message, 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the message caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the message media. Supported only for animation, live photo, paid media, photo, video and widget messages.|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editmessagechecklist.md -->
# editMessageChecklist

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editMessageChecklist](/bots/api#editmessagechecklist).

Use this method to edit a checklist on behalf of a connected business account. On success, the edited [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection on behalf of which the message to be edited was sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot in the format `@username`|
|message_id|Integer|Yes|Unique identifier for the target message|
|checklist|[InputChecklist](/bots/api/types/inputchecklist.md)|Yes|A JSON-serialized object for the new checklist|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for the new [inline keyboard](/bots/features.md#inline-keyboards) for the message|

<!-- hew:origin /bots/api/methods/editmessagelivelocation.md -->
# editMessageLiveLocation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editMessageLiveLocation](/bots/api#editmessagelivelocation).

Use this method to edit live location messages. A location can be edited until its *live_period* expires or editing is explicitly disabled by a call to [stopMessageLiveLocation](/bots/api/methods/stopmessagelivelocation.md). On success, if the edited message is not an inline message, the edited [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message to be edited was sent|
|chat_id|Integer or String|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the message to edit.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|
|latitude|Float|Yes|Latitude of new location|
|longitude|Float|Yes|Longitude of new location|
|live_period|Integer|Optional|New period in seconds during which the location can be updated, starting from the message send date. If 0x7FFFFFFF is specified, then the location can be updated forever. Otherwise, the new value must not exceed the current *live_period* by more than a day, and the live location expiration date must remain within the next 90 days. If not specified, then *live_period* remains unchanged.|
|horizontal_accuracy|Float|Optional|The radius of uncertainty for the location, measured in meters; 0-1500|
|heading|Integer|Optional|Direction in which the user is moving, in degrees. Must be between 1 and 360 if specified.|
|proximity_alert_radius|Integer|Optional|The maximum distance for proximity alerts about approaching another chat member, in meters. Must be between 1 and 100000 if specified.|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for a new [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editmessagemedia.md -->
# editMessageMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editMessageMedia](/bots/api#editmessagemedia).

Use this method to edit animation, audio, document, live photo, photo, or video messages, or to replace a text or a rich message with media. If a message is part of a message album, then it can be edited only to an audio for audio albums, only to a document for document albums and to a photo, a live photo, or a video otherwise. When an inline message is edited, a new file can't be uploaded; use a previously uploaded file via its file_id or specify a URL. On success, if the edited message is not an inline message, the edited [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned. Note that business messages that were not sent by the bot and do not contain an inline keyboard can only be edited within **48 hours** from the time they were sent.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message to be edited was sent|
|chat_id|Integer or String|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the message to edit.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|
|media|[InputMedia](/bots/api/types/inputmedia.md)|Yes|A JSON-serialized object for the new media content of the message|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for a new [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editmessagereplymarkup.md -->
# editMessageReplyMarkup

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editMessageReplyMarkup](/bots/api#editmessagereplymarkup).

Use this method to edit only the reply markup of messages. On success, if the edited message is not an inline message, the edited [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned. Note that business messages that were not sent by the bot and do not contain an inline keyboard can only be edited within **48 hours** from the time they were sent.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message to be edited was sent|
|chat_id|Integer or String|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the message to edit.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editmessagetext.md -->
# editMessageText

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editMessageText](/bots/api#editmessagetext).

Use this method to edit text, rich and [game](/bots/api.md#games) messages. On success, if the edited message is not an inline message, the edited [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned. Note that business messages that were not sent by the bot and do not contain an inline keyboard can only be edited within **48 hours** from the time they were sent.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message to be edited was sent|
|chat_id|Integer or String|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the message to edit.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|
|text|String|Optional|New text of the message, 1-4096 characters after entity parsing; required if *rich_message* isn't specified|
|parse_mode|String|Optional|Mode for parsing entities in the message text. See [formatting options](/bots/api/formatting.md) for more details.|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in message text, which can be specified instead of *parse_mode*|
|link_preview_options|[LinkPreviewOptions](/bots/api/types/linkpreviewoptions.md)|Optional|Link preview generation options for the message|
|rich_message|[InputRichMessage](/bots/api/types/inputrichmessage.md)|Optional|New rich content of the message; required if *text* isn't specified. Direct upload of new files and explicit upload of files by a URL aren't supported when an inline message is edited.|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/editmessagewidgetdata.md -->
# editMessageWidgetData

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editMessageWidgetData](/bots/api#editmessagewidgetdata).

Use this method to edit data of a widget in a message sent by the bot or via the bot (for inline bots). Public data of a shared widget can be changed at most once per second. On success, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat or username of the target supergroup in the format `@username`.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the message with the widget.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|
|public_data|String|Optional|New public data of the widget, 0-1024 bytes; pass an empty string to remove the public data. If omitted, then the public data isn't changed.|
|chat_data|String|Optional|New data of the widget, which is specific to the message, 0-1024 bytes; pass an empty string to remove the data. If omitted, then the data isn't changed.|

<!-- hew:origin /bots/api/methods/editsharedwidgetdata.md -->
# editSharedWidgetData

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editSharedWidgetData](/bots/api#editsharedwidgetdata).

Use this method to edit public data of a shared widget created by the bot. A shared widget can be edited at most once per second. On success, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|widget_id|String|Yes|Unique identifier of the shared widget|
|public_data|String|Yes|New public data of the widget, 0-1024 bytes; pass an empty string to remove the public data|
|cache_time|Integer|Optional|The maximum amount of time in seconds that the public data of the widget may be cached client-side; 5-3600. If omitted, then the current value is kept, which is 30 by default.|

<!-- hew:origin /bots/api/methods/editstory.md -->
# editStory

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editStory](/bots/api#editstory).

Edits a story previously posted by the bot on behalf of a managed business account. Requires the *can_manage_stories* business bot right. Returns [Story](/bots/api/types/story.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|story_id|Integer|Yes|Unique identifier of the story to edit|
|content|[InputStoryContent](/bots/api/types/inputstorycontent.md)|Yes|Content of the story|
|caption|String|Optional|Caption of the story, 0-2048 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the story caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|areas|Array of [StoryArea](/bots/api/types/storyarea.md)|Optional|A JSON-serialized list of clickable areas to be shown on the story|

<!-- hew:origin /bots/api/methods/edituserstarsubscription.md -->
# editUserStarSubscription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [editUserStarSubscription](/bots/api#edituserstarsubscription).

Allows the bot to cancel or re-enable extension of a subscription paid in Telegram Stars. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Identifier of the user whose subscription will be edited|
|telegram_payment_charge_id|String|Yes|Telegram payment identifier for the subscription|
|is_canceled|Boolean|Yes|Pass *True* to cancel extension of the user subscription; the subscription must be active up to the end of the current subscription period. Pass *False* to allow the user to re-enable a subscription that was previously canceled by the bot.|

<!-- hew:origin /bots/api/methods/exportchatinvitelink.md -->
# exportChatInviteLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [exportChatInviteLink](/bots/api#exportchatinvitelink).

Use this method to generate a new primary invite link for a chat; any previously generated primary link is revoked. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Returns the new invite link as *String* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|

>Note: Each administrator in a chat generates their own invite links. Bots can't use invite links generated by other administrators. If you want your bot to work with invite links, it will need to generate its own link using [exportChatInviteLink](/bots/api/methods/exportchatinvitelink.md) or by calling the [getChat](/bots/api/methods/getchat.md) method. If your bot needs to generate a new primary invite link replacing its previous one, use [exportChatInviteLink](/bots/api/methods/exportchatinvitelink.md) again.

<!-- hew:origin /bots/api/methods/forwardmessage.md -->
# forwardMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [forwardMessage](/bots/api#forwardmessage).

Use this method to forward messages of any kind. Service messages and messages with protected content can't be forwarded. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be forwarded; required if the message is forwarded to a direct messages chat|
|from_chat_id|Integer or String|Yes|Unique identifier for the chat where the original message was sent (or username of the target bot, supergroup, or channel in the format `@username`)|
|video_start_timestamp|Integer|Optional|New start timestamp for the forwarded video in the message|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the forwarded message from forwarding and saving|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; only available when forwarding to private chats|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only|
|message_id|Integer|Yes|Message identifier in the chat specified in *from_chat_id*|

<!-- hew:origin /bots/api/methods/forwardmessages.md -->
# forwardMessages

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [forwardMessages](/bots/api#forwardmessages).

Use this method to forward multiple messages of any kind. If some of the specified messages can't be found or forwarded, they are skipped. Service messages and messages with protected content can't be forwarded. Album grouping is kept for forwarded messages. On success, an Array of [MessageId](/bots/api/types/messageid.md) of the sent messages is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the messages will be forwarded; required if the messages are forwarded to a direct messages chat|
|from_chat_id|Integer or String|Yes|Unique identifier for the chat where the original messages were sent (or username of the target bot, supergroup, or channel in the format `@username`)|
|message_ids|Array of Integer|Yes|A JSON-serialized list of 1-100 identifiers of messages in the chat *from_chat_id* to forward. The identifiers must be specified in a strictly increasing order.|
|disable_notification|Boolean|Optional|Sends the messages [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the forwarded messages from forwarding and saving|

<!-- hew:origin /bots/api/methods/getavailablegifts.md -->
# getAvailableGifts

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getAvailableGifts](/bots/api#getavailablegifts).

Returns the list of gifts that can be sent by the bot to users and channel chats. Requires no parameters. Returns a [Gifts](/bots/api/types/gifts.md) object.

<!-- hew:origin /bots/api/methods/getbusinessaccountgifts.md -->
# getBusinessAccountGifts

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getBusinessAccountGifts](/bots/api#getbusinessaccountgifts).

Returns the gifts received and owned by a managed business account. Requires the *can_view_gifts_and_stars* business bot right. Returns [OwnedGifts](/bots/api/types/ownedgifts.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|exclude_unsaved|Boolean|Optional|Pass *True* to exclude gifts that aren't saved to the account's profile page|
|exclude_saved|Boolean|Optional|Pass *True* to exclude gifts that are saved to the account's profile page|
|exclude_unlimited|Boolean|Optional|Pass *True* to exclude gifts that can be purchased an unlimited number of times|
|exclude_limited_upgradable|Boolean|Optional|Pass *True* to exclude gifts that can be purchased a limited number of times and can be upgraded to unique|
|exclude_limited_non_upgradable|Boolean|Optional|Pass *True* to exclude gifts that can be purchased a limited number of times and can't be upgraded to unique|
|exclude_unique|Boolean|Optional|Pass *True* to exclude unique gifts|
|exclude_from_blockchain|Boolean|Optional|Pass *True* to exclude gifts that were assigned from the TON blockchain and can't be resold or transferred in Telegram|
|sort_by_price|Boolean|Optional|Pass *True* to sort results by gift price instead of send date. Sorting is applied before pagination.|
|offset|String|Optional|Offset of the first entry to return as received from the previous request; use an empty string to get the first chunk of results|
|limit|Integer|Optional|The maximum number of gifts to be returned; 1-100. Defaults to 100.|

<!-- hew:origin /bots/api/methods/getbusinessaccountstarbalance.md -->
# getBusinessAccountStarBalance

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getBusinessAccountStarBalance](/bots/api#getbusinessaccountstarbalance).

Returns the amount of Telegram Stars owned by a managed business account. Requires the *can_view_gifts_and_stars* business bot right. Returns [StarAmount](/bots/api/types/staramount.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|

<!-- hew:origin /bots/api/methods/getbusinessconnection.md -->
# getBusinessConnection

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getBusinessConnection](/bots/api#getbusinessconnection).

Use this method to get information about the connection of the bot with a business account. Returns a [BusinessConnection](/bots/api/types/businessconnection.md) object on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|

<!-- hew:origin /bots/api/methods/getchat.md -->
# getChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getChat](/bots/api#getchat).

Use this method to get up-to-date information about the chat. Returns a [ChatFullInfo](/bots/api/types/chatfullinfo.md) object on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup or channel in the format `@username`|

<!-- hew:origin /bots/api/methods/getchatadministrators.md -->
# getChatAdministrators

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getChatAdministrators](/bots/api#getchatadministrators).

Use this method to get a list of administrators in a chat. Returns an Array of [ChatMember](/bots/api/types/chatmember.md) objects.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup or channel in the format `@username`|
|return_bots|Boolean|Optional|Pass *True* to additionally receive all bots that are administrators of the chat. By default, bots other than the current bot are omitted.|

<!-- hew:origin /bots/api/methods/getchatgifts.md -->
# getChatGifts

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getChatGifts](/bots/api#getchatgifts).

Returns the gifts owned by a chat. Returns [OwnedGifts](/bots/api/types/ownedgifts.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|exclude_unsaved|Boolean|Optional|Pass *True* to exclude gifts that aren't saved to the chat's profile page. Always *True*, unless the bot has the *can_post_messages* administrator right in the channel.|
|exclude_saved|Boolean|Optional|Pass *True* to exclude gifts that are saved to the chat's profile page. Always *False*, unless the bot has the *can_post_messages* administrator right in the channel.|
|exclude_unlimited|Boolean|Optional|Pass *True* to exclude gifts that can be purchased an unlimited number of times|
|exclude_limited_upgradable|Boolean|Optional|Pass *True* to exclude gifts that can be purchased a limited number of times and can be upgraded to unique|
|exclude_limited_non_upgradable|Boolean|Optional|Pass *True* to exclude gifts that can be purchased a limited number of times and can't be upgraded to unique|
|exclude_from_blockchain|Boolean|Optional|Pass *True* to exclude gifts that were assigned from the TON blockchain and can't be resold or transferred in Telegram|
|exclude_unique|Boolean|Optional|Pass *True* to exclude unique gifts|
|sort_by_price|Boolean|Optional|Pass *True* to sort results by gift price instead of send date. Sorting is applied before pagination.|
|offset|String|Optional|Offset of the first entry to return as received from the previous request; use an empty string to get the first chunk of results|
|limit|Integer|Optional|The maximum number of gifts to be returned; 1-100. Defaults to 100.|

<!-- hew:origin /bots/api/methods/getchatmember.md -->
# getChatMember

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getChatMember](/bots/api#getchatmember).

Use this method to get information about a member of a chat. The method is only guaranteed to work for other users if the bot is an administrator in the chat. Returns a [ChatMember](/bots/api/types/chatmember.md) object on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup or channel in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|

<!-- hew:origin /bots/api/methods/getchatmembercount.md -->
# getChatMemberCount

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getChatMemberCount](/bots/api#getchatmembercount).

Use this method to get the number of members in a chat. Returns *Integer* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup or channel in the format `@username`|

<!-- hew:origin /bots/api/methods/getchatmenubutton.md -->
# getChatMenuButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getChatMenuButton](/bots/api#getchatmenubutton).

Use this method to get the current value of the bot's menu button in a private chat, or the default menu button. Returns [MenuButton](/bots/api/types/menubutton.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer|Optional|Unique identifier for the target private chat. If not specified, the bot's default menu button will be returned.|

<!-- hew:origin /bots/api/methods/getchatsharethemebackdrops.md -->
# getChatShareThemeBackdrops

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getChatShareThemeBackdrops](/bots/api#getchatsharethemebackdrops).

Use this method to get the list of backdrops, which can be used as the background of a theme of the screen for sharing a link to a user or a chat. Requires no parameters. Returns a [ChatShareThemeBackdrops](/bots/api/types/chatsharethemebackdrops.md) object.

<!-- hew:origin /bots/api/methods/getcustomemojistickers.md -->
# getCustomEmojiStickers

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getCustomEmojiStickers](/bots/api#getcustomemojistickers).

Use this method to get information about custom emoji stickers by their identifiers. Returns an Array of [Sticker](/bots/api/types/sticker.md) objects.

|Parameter|Type|Required|Description|
|-----------|
|custom_emoji_ids|Array of String|Yes|A JSON-serialized list of custom emoji identifiers. At most 200 custom emoji identifiers can be specified.|

<!-- hew:origin /bots/api/methods/getfile.md -->
# getFile

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getFile](/bots/api#getfile).

Use this method to get basic information about a file and prepare it for downloading. For the moment, bots can download files of up to 20MB in size. On success, a [File](/bots/api/types/file.md) object is returned. The file can then be downloaded via the link `https://api.telegram.org/file/bot<token>/<file_path>`, where `<file_path>` is taken from the response. It is guaranteed that the link will be valid for at least 1 hour. When the link expires, a new one can be requested by calling [getFile](/bots/api/methods/getfile.md) again.

|Parameter|Type|Required|Description|
|-----------|
|file_id|String|Yes|File identifier to get information about|

**Note:** This function may not preserve the original file name and MIME type. You should save the file's MIME type and name (if available) when the File object is received.

<!-- hew:origin /bots/api/methods/getforumtopiciconstickers.md -->
# getForumTopicIconStickers

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getForumTopicIconStickers](/bots/api#getforumtopiciconstickers).

Use this method to get custom emoji stickers, which can be used as a forum topic icon by any user. Requires no parameters. Returns an Array of [Sticker](/bots/api/types/sticker.md) objects.

<!-- hew:origin /bots/api/methods/getgamehighscores.md -->
# getGameHighScores

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getGameHighScores](/bots/api#getgamehighscores).

Use this method to get data for high score tables. Will return the score of the specified user and several of their neighbors in a game. Returns an Array of [GameHighScore](/bots/api/types/gamehighscore.md) objects.

>This method will currently return scores for the target user, plus two of their closest neighbors on each side. Will also return the top three users if the user and their neighbors are not among them. Please note that this behavior is subject to change.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Target user id|
|chat_id|Integer|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the sent message.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|

<!-- hew:origin /bots/api/methods/getmanagedbotaccesssettings.md -->
# getManagedBotAccessSettings

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getManagedBotAccessSettings](/bots/api#getmanagedbotaccesssettings).

Use this method to get the access settings of a managed bot. Returns a [BotAccessSettings](/bots/api/types/botaccesssettings.md) object on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier of the managed bot whose access settings will be returned|

<!-- hew:origin /bots/api/methods/getmanagedbottoken.md -->
# getManagedBotToken

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getManagedBotToken](/bots/api#getmanagedbottoken).

Use this method to get the token of a managed bot. Returns the token as *String* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier of the managed bot whose token will be returned|

<!-- hew:origin /bots/api/methods/getme.md -->
# getMe

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getMe](/bots/api#getme).

A simple method for testing your bot's authentication token. Requires no parameters. Returns information about the bot in the form of a [BotFullInfo](/bots/api/types/botfullinfo.md) object.

<!-- hew:origin /bots/api/methods/getmycommands.md -->
# getMyCommands

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getMyCommands](/bots/api#getmycommands).

Use this method to get the current list of the bot's commands for the given scope and user language. Returns an Array of [BotCommand](/bots/api/types/botcommand.md) objects. If commands aren't set, an empty list is returned.

|Parameter|Type|Required|Description|
|-----------|
|scope|[BotCommandScope](/bots/api/types/botcommandscope.md)|Optional|A JSON-serialized object, describing scope of users. Defaults to [BotCommandScopeDefault](/bots/api/types/botcommandscopedefault.md).|
|language_code|String|Optional|A two-letter ISO 639-1 language code or an empty string|

<!-- hew:origin /bots/api/methods/getmydefaultadministratorrights.md -->
# getMyDefaultAdministratorRights

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getMyDefaultAdministratorRights](/bots/api#getmydefaultadministratorrights).

Use this method to get the current default administrator rights of the bot. Returns [ChatAdministratorRights](/bots/api/types/chatadministratorrights.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|for_channels|Boolean|Optional|Pass *True* to get the default administrator rights of the bot in channels. Otherwise, the default administrator rights of the bot for groups and supergroups will be returned.|

<!-- hew:origin /bots/api/methods/getmydescription.md -->
# getMyDescription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getMyDescription](/bots/api#getmydescription).

Use this method to get the current bot description for the given user language. Returns [BotDescription](/bots/api/types/botdescription.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|language_code|String|Optional|A two-letter ISO 639-1 language code or an empty string|

<!-- hew:origin /bots/api/methods/getmyname.md -->
# getMyName

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getMyName](/bots/api#getmyname).

Use this method to get the current bot name for the given user language. Returns [BotName](/bots/api/types/botname.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|language_code|String|Optional|A two-letter ISO 639-1 language code or an empty string|

<!-- hew:origin /bots/api/methods/getmyshortdescription.md -->
# getMyShortDescription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getMyShortDescription](/bots/api#getmyshortdescription).

Use this method to get the current bot short description for the given user language. Returns [BotShortDescription](/bots/api/types/botshortdescription.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|language_code|String|Optional|A two-letter ISO 639-1 language code or an empty string|

<!-- hew:origin /bots/api/methods/getmystarbalance.md -->
# getMyStarBalance

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getMyStarBalance](/bots/api#getmystarbalance).

A method to get the current Telegram Stars balance of the bot. Requires no parameters. On success, returns a [StarAmount](/bots/api/types/staramount.md) object.

<!-- hew:origin /bots/api/methods/getstartransactions.md -->
# getStarTransactions

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getStarTransactions](/bots/api#getstartransactions).

Returns the bot's Telegram Star transactions in chronological order. On success, returns a [StarTransactions](/bots/api/types/startransactions.md) object.

|Parameter|Type|Required|Description|
|-----------|
|offset|Integer|Optional|Number of transactions to skip in the response|
|limit|Integer|Optional|The maximum number of transactions to be retrieved. Values between 1-100 are accepted. Defaults to 100.|

<!-- hew:origin /bots/api/methods/getstickerset.md -->
# getStickerSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getStickerSet](/bots/api#getstickerset).

Use this method to get a sticker set. On success, a [StickerSet](/bots/api/types/stickerset.md) object is returned.

|Parameter|Type|Required|Description|
|-----------|
|name|String|Yes|Name of the sticker set|

<!-- hew:origin /bots/api/methods/getuniquegift.md -->
# getUniqueGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getUniqueGift](/bots/api#getuniquegift).

Use this method to get information about a unique gift by its name. Returns a [UniqueGift](/bots/api/types/uniquegift.md) object on success.

|Parameter|Type|Required|Description|
|-----------|
|name|String|Yes|Unique name of the gift|

<!-- hew:origin /bots/api/methods/getupdates.md -->
# getUpdates

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getUpdates](/bots/api#getupdates).

Use this method to receive incoming updates using long polling ([wiki](https://en.wikipedia.org/wiki/Push_technology#Long_polling)). Returns an Array of [Update](/bots/api/types/update.md) objects.

|Parameter|Type|Required|Description|
|-----------|
|offset|Integer|Optional|Identifier of the first update to be returned. Must be greater by one than the highest among the identifiers of previously received updates. By default, updates starting with the earliest unconfirmed update are returned. An update is considered confirmed as soon as [getUpdates](/bots/api/methods/getupdates.md) is called with an *offset* higher than its *update_id*. The negative offset can be specified to retrieve updates starting from *-offset* update from the end of the updates queue. All previous updates will be forgotten.|
|limit|Integer|Optional|Limits the number of updates to be retrieved. Values between 1-100 are accepted. Defaults to 100.|
|timeout|Integer|Optional|Timeout in seconds for long polling. Defaults to 0, i.e. usual short polling. Should be positive; short polling should be used for testing purposes only.|
|allowed_updates|Array of String|Optional|A JSON-serialized list of the update types you want your bot to receive. For example, specify `["message", "edited_channel_post", "callback_query"]` to only receive updates of these types. See [Update](/bots/api/types/update.md) for a complete list of available update types. Specify an empty list to receive all update types except *chat_member*, *message_reaction*, and *message_reaction_count* (default). If not specified, the previous setting will be used. \
\
Please note that this parameter doesn't affect updates created before the call to getUpdates, so unwanted updates may be received for a short period of time.|

>**Notes**
**1.** This method will not work if an outgoing webhook is set up.
**2.** In order to avoid getting duplicate updates, recalculate *offset* after each server response.

<!-- hew:origin /bots/api/methods/getuserchatboosts.md -->
# getUserChatBoosts

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getUserChatBoosts](/bots/api#getuserchatboosts).

Use this method to get the list of boosts added to a chat by a user. Requires administrator rights in the chat. Returns a [UserChatBoosts](/bots/api/types/userchatboosts.md) object.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the chat or username of the channel in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|

<!-- hew:origin /bots/api/methods/getusergifts.md -->
# getUserGifts

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getUserGifts](/bots/api#getusergifts).

Returns the gifts owned and hosted by a user. Returns [OwnedGifts](/bots/api/types/ownedgifts.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the user|
|exclude_unlimited|Boolean|Optional|Pass *True* to exclude gifts that can be purchased an unlimited number of times|
|exclude_limited_upgradable|Boolean|Optional|Pass *True* to exclude gifts that can be purchased a limited number of times and can be upgraded to unique|
|exclude_limited_non_upgradable|Boolean|Optional|Pass *True* to exclude gifts that can be purchased a limited number of times and can't be upgraded to unique|
|exclude_from_blockchain|Boolean|Optional|Pass *True* to exclude gifts that were assigned from the TON blockchain and can't be resold or transferred in Telegram|
|exclude_unique|Boolean|Optional|Pass *True* to exclude unique gifts|
|sort_by_price|Boolean|Optional|Pass *True* to sort results by gift price instead of send date. Sorting is applied before pagination.|
|offset|String|Optional|Offset of the first entry to return as received from the previous request; use an empty string to get the first chunk of results|
|limit|Integer|Optional|The maximum number of gifts to be returned; 1-100. Defaults to 100.|

<!-- hew:origin /bots/api/methods/getuserpersonalchatmessages.md -->
# getUserPersonalChatMessages

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getUserPersonalChatMessages](/bots/api#getuserpersonalchatmessages).

Use this method to get the last messages from the personal chat (i.e., the chat currently added to their profile) of a given user. On success, an Array of [Message](/bots/api/types/message.md) objects is returned.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier for the target user|
|limit|Integer|Yes|The maximum number of messages to return; 1-20|

<!-- hew:origin /bots/api/methods/getuserprofileaudios.md -->
# getUserProfileAudios

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getUserProfileAudios](/bots/api#getuserprofileaudios).

Use this method to get a list of profile audios for a user. Returns a [UserProfileAudios](/bots/api/types/userprofileaudios.md) object.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the target user|
|offset|Integer|Optional|Sequential number of the first audio to be returned. By default, all audios are returned.|
|limit|Integer|Optional|Limits the number of audios to be retrieved. Values between 1-100 are accepted. Defaults to 100.|

<!-- hew:origin /bots/api/methods/getuserprofilephotos.md -->
# getUserProfilePhotos

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getUserProfilePhotos](/bots/api#getuserprofilephotos).

Use this method to get a list of profile pictures for a user. Returns a [UserProfilePhotos](/bots/api/types/userprofilephotos.md) object.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the target user|
|offset|Integer|Optional|Sequential number of the first photo to be returned. By default, all photos are returned.|
|limit|Integer|Optional|Limits the number of photos to be retrieved. Values between 1-100 are accepted. Defaults to 100.|

<!-- hew:origin /bots/api/methods/getwebhookinfo.md -->
# getWebhookInfo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [getWebhookInfo](/bots/api#getwebhookinfo).

Use this method to get the current webhook status. Requires no parameters. On success, returns a [WebhookInfo](/bots/api/types/webhookinfo.md) object. If the bot is using [getUpdates](/bots/api/methods/getupdates.md), it will return an object with the *url* field empty.

<!-- hew:origin /bots/api/methods/giftpremiumsubscription.md -->
# giftPremiumSubscription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [giftPremiumSubscription](/bots/api#giftpremiumsubscription).

Gifts a Telegram Premium subscription to the given user. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the target user who will receive a Telegram Premium subscription|
|month_count|Integer|Yes|Number of months the Telegram Premium subscription will be active for the user; must be one of 3, 6, or 12|
|star_count|Integer|Yes|Number of Telegram Stars to pay for the Telegram Premium subscription; must be 1000 for 3 months, 1500 for 6 months, and 2500 for 12 months|
|text|String|Optional|Text that will be shown along with the service message about the subscription; 0-128 characters|
|text_parse_mode|String|Optional|Mode for parsing entities in the text. See [formatting options](/bots/api/formatting.md) for more details. Entities other than "bold", "italic", "underline", "strikethrough", "spoiler", "custom_emoji", and "date_time" are ignored.|
|text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the gift text. It can be specified instead of *text_parse_mode*. Entities other than "bold", "italic", "underline", "strikethrough", "spoiler", "custom_emoji", and "date_time" are ignored.|

<!-- hew:origin /bots/api/methods/hidegeneralforumtopic.md -->
# hideGeneralForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [hideGeneralForumTopic](/bots/api#hidegeneralforumtopic).

Use this method to hide the 'General' topic in a forum supergroup chat. The bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right. The topic will be automatically closed if it was open. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|

<!-- hew:origin /bots/api/methods/leavechat.md -->
# leaveChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [leaveChat](/bots/api#leavechat).

Use this method for your bot to leave a group, supergroup or channel. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup or channel in the format `@username`. Channel direct messages chats aren't supported; leave the corresponding channel instead.|

<!-- hew:origin /bots/api/methods/logout.md -->
# logOut

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [logOut](/bots/api#logout).

Use this method to log out from the cloud Bot API server before launching the bot locally. You **must** log out the bot before running it locally; otherwise, there is no guarantee that the bot will receive updates. After a successful call, you can immediately log in on a local server, but will not be able to log back in to the cloud Bot API server for 10 minutes. Returns *True* on success. Requires no parameters.

<!-- hew:origin /bots/api/methods/pinchatmessage.md -->
# pinChatMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [pinChatMessage](/bots/api#pinchatmessage).

Use this method to add a message to the list of pinned messages in a chat. In private chats and channel direct messages chats, all non-service messages can be pinned. Conversely, the bot must be an administrator with the 'can_pin_messages' right or the 'can_edit_messages' right to pin messages in groups and channels respectively. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be pinned|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|message_id|Integer|Yes|Identifier of a message to pin|
|disable_notification|Boolean|Optional|Pass *True* if it is not necessary to send a notification to all chat members about the new pinned message. Notifications are always disabled in channels and private chats.|

<!-- hew:origin /bots/api/methods/poststory.md -->
# postStory

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [postStory](/bots/api#poststory).

Posts a story on behalf of a managed business account. Requires the *can_manage_stories* business bot right. Returns [Story](/bots/api/types/story.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|content|[InputStoryContent](/bots/api/types/inputstorycontent.md)|Yes|Content of the story|
|active_period|Integer|Yes|Period after which the story is moved to the archive, in seconds; must be one of `6 * 3600`, `12 * 3600`, `86400`, or `2 * 86400`|
|caption|String|Optional|Caption of the story, 0-2048 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the story caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|areas|Array of [StoryArea](/bots/api/types/storyarea.md)|Optional|A JSON-serialized list of clickable areas to be shown on the story|
|post_to_chat_page|Boolean|Optional|Pass *True* to keep the story accessible after it expires|
|protect_content|Boolean|Optional|Pass *True* if the content of the story must be protected from forwarding and screenshotting|

<!-- hew:origin /bots/api/methods/promotechatmember.md -->
# promoteChatMember

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [promoteChatMember](/bots/api#promotechatmember).

Use this method to promote or demote a user in a supergroup or a channel. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Pass *False* for all boolean parameters to demote a user. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|
|is_anonymous|Boolean|Optional|Pass *True* if the administrator's presence in the chat is hidden|
|can_manage_chat|Boolean|Optional|Pass *True* if the administrator can access the chat event log, get boost list, see hidden supergroup and channel members, report spam messages, ignore slow mode, and send messages to the chat without paying Telegram Stars. Implied by any other administrator privilege.|
|can_delete_messages|Boolean|Optional|Pass *True* if the administrator can delete messages of other users|
|can_manage_video_chats|Boolean|Optional|Pass *True* if the administrator can manage video chats|
|can_restrict_members|Boolean|Optional|Pass *True* if the administrator can restrict, ban or unban chat members, or access supergroup statistics. For backward compatibility, defaults to *True* for promotions of channel administrators.|
|can_promote_members|Boolean|Optional|Pass *True* if the administrator can add new administrators with a subset of their own privileges or demote administrators that they have promoted, directly or indirectly (promoted by administrators that were appointed by him)|
|can_change_info|Boolean|Optional|Pass *True* if the administrator can change the chat title, photo and other settings|
|can_invite_users|Boolean|Optional|Pass *True* if the administrator can invite new users to the chat|
|can_post_stories|Boolean|Optional|Pass *True* if the administrator can post stories to the chat|
|can_edit_stories|Boolean|Optional|Pass *True* if the administrator can edit stories posted by other users, post stories to the chat page, pin chat stories, and access the chat's story archive|
|can_delete_stories|Boolean|Optional|Pass *True* if the administrator can delete stories posted by other users|
|can_post_messages|Boolean|Optional|Pass *True* if the administrator can post messages in the channel, approve suggested posts, or access channel statistics; for channels only|
|can_edit_messages|Boolean|Optional|Pass *True* if the administrator can edit messages of other users and can pin messages; for channels only|
|can_pin_messages|Boolean|Optional|Pass *True* if the administrator can pin messages; for supergroups only|
|can_manage_topics|Boolean|Optional|Pass *True* if the user is allowed to create, rename, close, and reopen forum topics; for supergroups only|
|can_manage_direct_messages|Boolean|Optional|Pass *True* if the administrator can manage direct messages within the channel and decline suggested posts; for channels only|
|can_manage_tags|Boolean|Optional|Pass *True* if the administrator can edit the tags of regular members; for groups and supergroups only|
|can_send_welcome_messages|Boolean|Optional|Pass *True* if the administrator can manage chat welcome messages or directly send them in the case of bots|

<!-- hew:origin /bots/api/methods/readbusinessmessage.md -->
# readBusinessMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [readBusinessMessage](/bots/api#readbusinessmessage).

Marks an incoming message as read on behalf of a business account. Requires the *can_read_messages* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection on behalf of which to read the message|
|chat_id|Integer|Yes|Unique identifier of the chat in which the message was received. The chat must have been active in the last 24 hours.|
|message_id|Integer|Yes|Unique identifier of the message to mark as read|

<!-- hew:origin /bots/api/methods/refundstarpayment.md -->
# refundStarPayment

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [refundStarPayment](/bots/api#refundstarpayment).

Refunds a successful payment in [Telegram Stars](https://t.me/BotNews/90). Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Identifier of the user whose payment will be refunded|
|telegram_payment_charge_id|String|Yes|Telegram payment identifier|

<!-- hew:origin /bots/api/methods/removebusinessaccountprofilephoto.md -->
# removeBusinessAccountProfilePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [removeBusinessAccountProfilePhoto](/bots/api#removebusinessaccountprofilephoto).

Removes the current profile photo of a managed business account. Requires the *can_edit_profile_photo* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|is_public|Boolean|Optional|Pass *True* to remove the public photo, which is visible even if the main photo is hidden by the business account's privacy settings. After the main photo is removed, the previous profile photo (if present) becomes the main photo.|

<!-- hew:origin /bots/api/methods/removechatverification.md -->
# removeChatVerification

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [removeChatVerification](/bots/api#removechatverification).

Removes verification from a chat that is currently verified [on behalf of the organization](https://telegram.org/verify#third-party-verification) represented by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|

<!-- hew:origin /bots/api/methods/removemyprofilephoto.md -->
# removeMyProfilePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [removeMyProfilePhoto](/bots/api#removemyprofilephoto).

Removes the profile photo of the bot. Requires no parameters. Returns *True* on success.

<!-- hew:origin /bots/api/methods/removeuserverification.md -->
# removeUserVerification

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [removeUserVerification](/bots/api#removeuserverification).

Removes verification from a user who is currently verified [on behalf of the organization](https://telegram.org/verify#third-party-verification) represented by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the target user|

<!-- hew:origin /bots/api/methods/reopenforumtopic.md -->
# reopenForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [reopenForumTopic](/bots/api#reopenforumtopic).

Use this method to reopen a closed topic in a forum supergroup chat. The bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right, unless it is the creator of the topic. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|message_thread_id|Integer|Yes|Unique identifier for the target message thread of the forum topic|

<!-- hew:origin /bots/api/methods/reopengeneralforumtopic.md -->
# reopenGeneralForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [reopenGeneralForumTopic](/bots/api#reopengeneralforumtopic).

Use this method to reopen a closed 'General' topic in a forum supergroup chat. The bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right. The topic will be automatically unhidden if it was hidden. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|

<!-- hew:origin /bots/api/methods/replacemanagedbottoken.md -->
# replaceManagedBotToken

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [replaceManagedBotToken](/bots/api#replacemanagedbottoken).

Use this method to revoke the current token of a managed bot and generate a new one. Returns the new token as *String* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier of the managed bot whose token will be replaced|

<!-- hew:origin /bots/api/methods/replacestickerinset.md -->
# replaceStickerInSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [replaceStickerInSet](/bots/api#replacestickerinset).

Use this method to replace an existing sticker in a sticker set with a new one. The method is equivalent to calling [deleteStickerFromSet](/bots/api/methods/deletestickerfromset.md), then [addStickerToSet](/bots/api/methods/addstickertoset.md), then [setStickerPositionInSet](/bots/api/methods/setstickerpositioninset.md). Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier of the sticker set owner|
|name|String|Yes|Sticker set name|
|old_sticker|String|Yes|File identifier of the replaced sticker|
|sticker|[InputSticker](/bots/api/types/inputsticker.md)|Yes|A JSON-serialized object with information about the added sticker. If exactly the same sticker had already been added to the set, then the set remains unchanged.|

<!-- hew:origin /bots/api/methods/repoststory.md -->
# repostStory

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [repostStory](/bots/api#repoststory).

Reposts a story on behalf of a business account from another business account. Both business accounts must be managed by the same bot, and the story on the source account must have been posted (or reposted) by the bot. Requires the *can_manage_stories* business bot right for both business accounts. Returns [Story](/bots/api/types/story.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|from_chat_id|Integer|Yes|Unique identifier of the chat which posted the story that should be reposted|
|from_story_id|Integer|Yes|Unique identifier of the story that should be reposted|
|active_period|Integer|Yes|Period after which the story is moved to the archive, in seconds; must be one of `6 * 3600`, `12 * 3600`, `86400`, or `2 * 86400`|
|post_to_chat_page|Boolean|Optional|Pass *True* to keep the story accessible after it expires|
|protect_content|Boolean|Optional|Pass *True* if the content of the story must be protected from forwarding and screenshotting|

<!-- hew:origin /bots/api/methods/restrictchatmember.md -->
# restrictChatMember

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [restrictChatMember](/bots/api#restrictchatmember).

Use this method to restrict a user in a supergroup. The bot must be an administrator in the supergroup for this to work and must have the appropriate administrator rights. Pass *True* for all permissions to lift restrictions from a user. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|
|permissions|[ChatPermissions](/bots/api/types/chatpermissions.md)|Yes|A JSON-serialized object for new user permissions|
|use_independent_chat_permissions|Boolean|Optional|Pass *True* if chat permissions are set independently. Otherwise, the *can_send_other_messages* and *can_add_web_page_previews* permissions will imply the *can_send_messages*, *can_send_audios*, *can_send_documents*, *can_send_photos*, *can_send_videos*, *can_send_video_notes*, and *can_send_voice_notes* permissions; the *can_send_polls* permission will imply the *can_send_messages* permission.|
|until_date|Integer|Optional|Date when restrictions will be lifted for the user; Unix time. If the user is restricted for more than 366 days or less than 30 seconds from the current time, they are considered to be restricted forever.|

<!-- hew:origin /bots/api/methods/revokechatinvitelink.md -->
# revokeChatInviteLink

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [revokeChatInviteLink](/bots/api#revokechatinvitelink).

Use this method to revoke an invite link created by the bot. If the primary link is revoked, a new link is automatically generated. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Returns the revoked invite link as a [ChatInviteLink](/bots/api/types/chatinvitelink.md) object.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier of the target chat or username of the target channel in the format `@username`|
|invite_link|String|Yes|The invite link to revoke|

<!-- hew:origin /bots/api/methods/savepreparedinlinemessage.md -->
# savePreparedInlineMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [savePreparedInlineMessage](/bots/api#savepreparedinlinemessage).

Stores a message that can be sent by a user of a Mini App. Returns a [PreparedInlineMessage](/bots/api/types/preparedinlinemessage.md) object.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the target user that can use the prepared message|
|result|[InlineQueryResult](/bots/api/types/inlinequeryresult.md)|Yes|A JSON-serialized object describing the message to be sent|
|allow_user_chats|Boolean|Optional|Pass *True* if the message can be sent to private chats with users|
|allow_bot_chats|Boolean|Optional|Pass *True* if the message can be sent to private chats with bots|
|allow_group_chats|Boolean|Optional|Pass *True* if the message can be sent to group and supergroup chats|
|allow_channel_chats|Boolean|Optional|Pass *True* if the message can be sent to channel chats|

<!-- hew:origin /bots/api/methods/savepreparedkeyboardbutton.md -->
# savePreparedKeyboardButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [savePreparedKeyboardButton](/bots/api#savepreparedkeyboardbutton).

Stores a keyboard button that can be used by a user within a Mini App. Returns a [PreparedKeyboardButton](/bots/api/types/preparedkeyboardbutton.md) object.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the target user that can use the button|
|button|[KeyboardButton](/bots/api/types/keyboardbutton.md)|Yes|A JSON-serialized object describing the button to be saved. The button must be of the type *request_users*, *request_chat*, or *request_managed_bot*.|

<!-- hew:origin /bots/api/methods/sendanimation.md -->
# sendAnimation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendAnimation](/bots/api#sendanimation).

Use this method to send animation files (GIF or H.264/MPEG-4 AVC video without sound). On success, the sent [Message](/bots/api/types/message.md) is returned. Bots can currently send animation files of up to 50 MB in size; this limit may be changed in the future.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|animation|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Animation to send. Pass a file_id as String to send an animation that exists on the Telegram servers (recommended), pass an HTTP URL as a String for Telegram to get an animation from the Internet, or upload a new animation using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files)|
|duration|Integer|Optional|Duration of sent animation in seconds|
|width|Integer|Optional|Animation width|
|height|Integer|Optional|Animation height|
|thumbnail|[InputFile](/bots/api/types/inputfile.md) or String|Optional|Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|Optional|Animation caption (may also be used when resending animations by *file_id*), 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the animation caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the message media|
|has_spoiler|Boolean|Optional|Pass *True* if the animation needs to be covered with a spoiler animation|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendaudio.md -->
# sendAudio

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendAudio](/bots/api#sendaudio).

Use this method to send audio files, if you want Telegram clients to display them in the music player. Your audio must be in the .MP3 or .M4A format. On success, the sent [Message](/bots/api/types/message.md) is returned. Bots can currently send audio files of up to 50 MB in size; this limit may be changed in the future.

For sending voice messages, use the [sendVoice](/bots/api/methods/sendvoice.md) method instead.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|audio|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Audio file to send. Pass a file_id as String to send an audio file that exists on the Telegram servers (recommended), pass an HTTP URL as a String for Telegram to get an audio file from the Internet, or upload a new one using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|Optional|Audio caption, 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the audio caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|duration|Integer|Optional|Duration of the audio in seconds|
|performer|String|Optional|Performer|
|title|String|Optional|Track name|
|thumbnail|[InputFile](/bots/api/types/inputfile.md) or String|Optional|Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendchataction.md -->
# sendChatAction

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendChatAction](/bots/api#sendchataction).

Use this method when you need to tell the user that something is happening on the bot's side. The status is set for 5 seconds or less (when a message arrives from your bot, Telegram clients clear its typing status). Returns *True* on success.

>Example: The [ImageBot](https://t.me/imagebot) needs some time to process a request and upload the image. Instead of sending a text message along the lines of "Retrieving image, please wait...", the bot may use [sendChatAction](/bots/api/methods/sendchataction.md) with *action* = *upload_photo*. The user will see a "sending photo" status for the bot.

We only recommend using this method when a response from the bot will take a **noticeable** amount of time to arrive.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the action will be sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot or supergroup in the format `@username`. Channel chats and channel direct messages chats aren't supported.|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread or topic of a forum; for supergroups and private chats of bots with forum topic mode enabled only|
|action|String|Yes|Type of action to broadcast. Choose one, depending on what the user is about to receive: *typing* for [text messages](/bots/api/methods/sendmessage.md), *upload_photo* for [photos](/bots/api/methods/sendphoto.md), *record_video* or *upload_video* for [videos](/bots/api/methods/sendvideo.md), *record_voice* or *upload_voice* for [voice notes](/bots/api/methods/sendvoice.md), *upload_document* for [general files](/bots/api/methods/senddocument.md), *choose_sticker* for [stickers](/bots/api/methods/sendsticker.md), *find_location* for [location data](/bots/api/methods/sendlocation.md), *record_video_note* or *upload_video_note* for [video notes](/bots/api/methods/sendvideonote.md).|

<!-- hew:origin /bots/api/methods/sendchatjoinrequestwebapp.md -->
# sendChatJoinRequestWebApp

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendChatJoinRequestWebApp](/bots/api#sendchatjoinrequestwebapp).

Use this method to process a received chat join request query by showing a Mini App to the user before deciding the outcome. Call [answerChatJoinRequestQuery](/bots/api/methods/answerchatjoinrequestquery.md) to resolve the join request query based on the user interaction with the Mini App. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_join_request_query_id|String|Yes|Unique identifier of the join request query|
|web_app_url|String|Yes|An HTTPS URL of a Web App to be opened with additional data as specified in [Initializing Web Apps](/bots/webapps.md#initializing-mini-apps)|

<!-- hew:origin /bots/api/methods/sendchecklist.md -->
# sendChecklist

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendChecklist](/bots/api#sendchecklist).

Use this method to send a checklist on behalf of a connected business account. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot in the format `@username`|
|checklist|[InputChecklist](/bots/api/types/inputchecklist.md)|Yes|A JSON-serialized object for the checklist to send|
|disable_notification|Boolean|Optional|Sends the message silently. Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|A JSON-serialized object for description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/sendcontact.md -->
# sendContact

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendContact](/bots/api#sendcontact).

Use this method to send phone contacts. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|phone_number|String|Yes|Contact's phone number|
|first_name|String|Yes|Contact's first name|
|last_name|String|Optional|Contact's last name|
|vcard|String|Optional|Additional data about the contact in the form of a [vCard](https://en.wikipedia.org/wiki/VCard), 0-2048 bytes|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/senddice.md -->
# sendDice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendDice](/bots/api#senddice).

Use this method to send an animated emoji that will display a random value. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|emoji|String|Optional|Emoji on which the dice throw animation is based. Currently, must be one of "🎲", "🎯", "🏀", "⚽", "🎳", or "🎰". Dice can have values 1-6 for "🎲", "🎯" and "🎳", values 1-5 for "🏀" and "⚽", and values 1-64 for "🎰". Defaults to "🎲".|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/senddocument.md -->
# sendDocument

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendDocument](/bots/api#senddocument).

Use this method to send general files. On success, the sent [Message](/bots/api/types/message.md) is returned. Bots can currently send files of any type of up to 50 MB in size; this limit may be changed in the future.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|document|[InputFile](/bots/api/types/inputfile.md) or String|Yes|File to send. Pass a file_id as String to send a file that exists on the Telegram servers (recommended), pass an HTTP URL as a String for Telegram to get a file from the Internet, or upload a new one using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files)|
|thumbnail|[InputFile](/bots/api/types/inputfile.md) or String|Optional|Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|Optional|Document caption (may also be used when resending documents by *file_id*), 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the document caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|disable_content_type_detection|Boolean|Optional|Disables automatic server-side content type detection for files uploaded using multipart/form-data|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendgame.md -->
# sendGame

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendGame](/bots/api#sendgame).

Use this method to send a game. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot in the format `@username`. Games can't be sent to channel direct messages chats and channel chats.|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|game_short_name|String|Yes|Short name of the game, serves as the unique identifier for the game. Set up your games via [@BotFather](https://t.me/botfather).|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards). If empty, one 'Play game_title' button will be shown. If not empty, the first button must launch the game.|

<!-- hew:origin /bots/api/methods/sendgift.md -->
# sendGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendGift](/bots/api#sendgift).

Sends a gift to the given user or channel chat. The gift can't be converted to Telegram Stars by the receiver. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Optional|Required if *chat_id* is not specified. Unique identifier of the target user who will receive the gift.|
|chat_id|Integer or String|Optional|Required if *user_id* is not specified. Unique identifier for the chat that will receive the gift or username of the channel in the format `@username`.|
|gift_id|String|Yes|Identifier of the gift; limited gifts can't be sent to channel chats|
|pay_for_upgrade|Boolean|Optional|Pass *True* to pay for the gift upgrade from the bot's balance, thereby making the upgrade free for the receiver|
|text|String|Optional|Text that will be shown along with the gift; 0-128 characters|
|text_parse_mode|String|Optional|Mode for parsing entities in the text. See [formatting options](/bots/api/formatting.md) for more details. Entities other than "bold", "italic", "underline", "strikethrough", "spoiler", "custom_emoji", and "date_time" are ignored.|
|text_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the gift text. It can be specified instead of *text_parse_mode*. Entities other than "bold", "italic", "underline", "strikethrough", "spoiler", "custom_emoji", and "date_time" are ignored.|

<!-- hew:origin /bots/api/methods/sendinvoice.md -->
# sendInvoice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendInvoice](/bots/api#sendinvoice).

Use this method to send invoices. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|title|String|Yes|Product name, 1-32 characters|
|description|String|Yes|Product description, 1-255 characters|
|payload|String|Yes|Bot-defined invoice payload, 1-128 bytes. This will not be displayed to the user; use it for your internal processes.|
|provider_token|String|Optional|Payment provider token, obtained via [@BotFather](https://t.me/botfather). Pass an empty string for payments in [Telegram Stars](https://t.me/BotNews/90).|
|currency|String|Yes|Three-letter ISO 4217 currency code, see [more on currencies](/bots/payments.md#supported-currencies). Pass "XTR" for payments in [Telegram Stars](https://t.me/BotNews/90).|
|prices|Array of [LabeledPrice](/bots/api/types/labeledprice.md)|Yes|Price breakdown, a JSON-serialized list of components (e.g. product price, tax, discount, delivery cost, delivery tax, bonus, etc.). Must contain exactly one item for payments in [Telegram Stars](https://t.me/BotNews/90).|
|max_tip_amount|Integer|Optional|The maximum accepted amount for tips in the *smallest units* of the currency (integer, **not** float/double). For example, for a maximum tip of `US$ 1.45` pass `max_tip_amount = 145`. See the *exp* parameter in [currencies.json](/bots/payments/currencies.json); it shows the number of digits past the decimal point for each currency (2 for the majority of currencies). Defaults to 0. Not supported for payments in [Telegram Stars](https://t.me/BotNews/90).|
|suggested_tip_amounts|Array of Integer|Optional|A JSON-serialized Array of suggested amounts of tips in the *smallest units* of the currency (integer, **not** float/double). At most 4 suggested tip amounts can be specified. The suggested tip amounts must be positive, passed in a strictly increasing order and must not exceed *max_tip_amount*.|
|start_parameter|String|Optional|Unique deep-linking parameter. If left empty, **forwarded copies** of the sent message will have a *Pay* button, allowing multiple users to pay directly from the forwarded message, using the same invoice. If non-empty, forwarded copies of the sent message will have a *URL* button with a deep link to the bot (instead of a *Pay* button), with the value used as the start parameter.|
|provider_data|String|Optional|JSON-serialized data about the invoice, which will be shared with the payment provider. A detailed description of the required fields should be provided by the payment provider.|
|photo_url|String|Optional|URL of the product photo for the invoice. Can be a photo of the goods or a marketing image for a service. People like it better when they see what they are paying for.|
|photo_size|Integer|Optional|Photo size in bytes|
|photo_width|Integer|Optional|Photo width|
|photo_height|Integer|Optional|Photo height|
|need_name|Boolean|Optional|Pass *True* if you require the user's full name to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_phone_number|Boolean|Optional|Pass *True* if you require the user's phone number to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_email|Boolean|Optional|Pass *True* if you require the user's email address to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|need_shipping_address|Boolean|Optional|Pass *True* if you require the user's shipping address to complete the order. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|send_phone_number_to_provider|Boolean|Optional|Pass *True* if the user's phone number should be sent to the provider. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|send_email_to_provider|Boolean|Optional|Pass *True* if the user's email address should be sent to the provider. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|is_flexible|Boolean|Optional|Pass *True* if the final price depends on the shipping method. Ignored for payments in [Telegram Stars](https://t.me/BotNews/90).|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards). If empty, one 'Pay `total price`' button will be shown. If not empty, the first button must be a Pay button.|

<!-- hew:origin /bots/api/methods/sendlivephoto.md -->
# sendLivePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendLivePhoto](/bots/api#sendlivephoto).

Use this method to send live photos. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|live_photo|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Live photo video to send. The video must be no longer than 10 seconds and must not exceed 10 MB in size. Pass a file_id as String to send a video that exists on the Telegram servers (recommended) or upload a new video using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files). Sending live photos by a URL is currently unsupported.|
|photo|[InputFile](/bots/api/types/inputfile.md) or String|Yes|The static photo to send. Pass a file_id as String to send a photo that exists on the Telegram servers (recommended) or upload a new photo using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files). Sending live photos by a URL is currently unsupported.|
|caption|String|Optional|Live photo caption (may also be used when resending live photos by *file_id*), 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the live photo caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the message media|
|has_spoiler|Boolean|Optional|Pass *True* if the live photo needs to be covered with a spoiler animation|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendlocation.md -->
# sendLocation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendLocation](/bots/api#sendlocation).

Use this method to send a point on the map. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|latitude|Float|Yes|Latitude of the location|
|longitude|Float|Yes|Longitude of the location|
|horizontal_accuracy|Float|Optional|The radius of uncertainty for the location, measured in meters; 0-1500|
|live_period|Integer|Optional|Period in seconds during which the location will be updated (see [Live Locations](https://telegram.org/blog/live-locations)), must be between 60 and 86400, or 0x7FFFFFFF for live locations that can be edited indefinitely. Must be 0 for ephemeral messages.|
|heading|Integer|Optional|For live locations, a direction in which the user is moving, in degrees. Must be between 1 and 360 if specified.|
|proximity_alert_radius|Integer|Optional|For live locations, a maximum distance for proximity alerts about approaching another chat member, in meters. Must be between 1 and 100000 if specified.|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendmediagroup.md -->
# sendMediaGroup

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendMediaGroup](/bots/api#sendmediagroup).

Use this method to send a group of photos, live photos, videos, documents or audios as an album. Documents and audio files can only be grouped in an album with messages of the same type. On success, an Array of [Message](/bots/api/types/message.md) objects that were sent is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the messages will be sent; required if the messages are sent to a direct messages chat|
|media|Array of [InputMediaAudio](/bots/api/types/inputmediaaudio.md), [InputMediaDocument](/bots/api/types/inputmediadocument.md), [InputMediaLivePhoto](/bots/api/types/inputmedialivephoto.md), [InputMediaPhoto](/bots/api/types/inputmediaphoto.md) and [InputMediaVideo](/bots/api/types/inputmediavideo.md)|Yes|A JSON-serialized Array describing messages to be sent, must include 2-10 items|
|disable_notification|Boolean|Optional|Sends messages [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent messages from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|

<!-- hew:origin /bots/api/methods/sendmessage.md -->
# sendMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendMessage](/bots/api#sendmessage).

Use this method to send text messages. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|text|String|Yes|Text of the message to be sent, 1-4096 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the message text. See [formatting options](/bots/api/formatting.md) for more details.|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in message text, which can be specified instead of *parse_mode*|
|link_preview_options|[LinkPreviewOptions](/bots/api/types/linkpreviewoptions.md)|Optional|Link preview generation options for the message|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendmessagedraft.md -->
# sendMessageDraft

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendMessageDraft](/bots/api#sendmessagedraft).

Use this method to stream a partial message to a user while the message is being generated. Note that the streamed draft is ephemeral and acts as a temporary 30-second preview - once the output is finalized, you **must** call [sendMessage](/bots/api/methods/sendmessage.md) with the complete message to persist it in the user's chat. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer|Yes|Unique identifier for the target private chat|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread|
|draft_id|Integer|Yes|Unique identifier of the message draft; must be non-zero. Changes to drafts with the same identifier are animated. Otherwise, the draft is replaced without animation.|
|text|String|Optional|Text of the message to be sent, 0-4096 characters after entities parsing. Pass an empty text to show a "Thinking..." placeholder.|
|parse_mode|String|Optional|Mode for parsing entities in the message text. See [formatting options](/bots/api/formatting.md) for more details.|
|entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in message text, which can be specified instead of *parse_mode*|
|can_stop|Boolean|Optional|Pass *True* to show the user a button to stop further drafts. The bot will receive an [Update](/bots/api/types/update.md) "stopped_message_generation" if the user presses the button.|
|keep_on_stop|Boolean|Optional|Pass *True* to keep the draft in the chat when the button is pressed. The draft will still disappear after a short time or if the bot sends a message. To fully preserve the partial draft, the bot should send it as a new message.|

<!-- hew:origin /bots/api/methods/sendpaidmedia.md -->
# sendPaidMedia

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendPaidMedia](/bots/api#sendpaidmedia).

Use this method to send paid media. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`. If the chat is a channel, all Telegram Star proceeds from this media will be credited to the chat's balance. Otherwise, they will be credited to the bot's balance.|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|star_count|Integer|Yes|The number of Telegram Stars that must be paid to buy access to the media; 1-25000|
|media|Array of [InputPaidMedia](/bots/api/types/inputpaidmedia.md)|Yes|A JSON-serialized Array describing the media to be sent; up to 10 items|
|payload|String|Optional|Bot-defined paid media payload, 0-128 bytes. This will not be displayed to the user; use it for your internal processes.|
|caption|String|Optional|Media caption, 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the media caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the message media|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendphoto.md -->
# sendPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendPhoto](/bots/api#sendphoto).

Use this method to send photos. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|photo|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Photo to send. Pass a file_id as String to send a photo that exists on the Telegram servers (recommended), pass an HTTP URL as a String for Telegram to get a photo from the Internet, or upload a new photo using multipart/form-data. The photo must be at most 10 MB in size. The photo's width and height must not exceed 10000 in total. Width and height ratio must be at most 20. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|Optional|Photo caption (may also be used when resending photos by *file_id*), 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the photo caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the message media|
|has_spoiler|Boolean|Optional|Pass *True* if the photo needs to be covered with a spoiler animation|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendpoll.md -->
# sendPoll

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendPoll](/bots/api#sendpoll).

Use this method to send a native poll. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`. Polls can't be sent to channel direct messages chats.|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|question|String|Yes|Poll question, 1-300 characters|
|question_parse_mode|String|Optional|Mode for parsing entities in the question. See [formatting options](/bots/api/formatting.md) for more details. Currently, only custom emoji entities are allowed.|
|question_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the poll question. It can be specified instead of *question_parse_mode*.|
|options|Array of [InputPollOption](/bots/api/types/inputpolloption.md)|Yes|A JSON-serialized list of 1-12 answer options|
|is_anonymous|Boolean|Optional|*True*, if the poll needs to be anonymous, defaults to *True*|
|type|String|Optional|Poll type, "quiz" or "regular", defaults to "regular"|
|allows_multiple_answers|Boolean|Optional|Pass *True* if the poll allows multiple answers, defaults to *False*|
|allows_revoting|Boolean|Optional|Pass *True* if the poll allows changing the chosen answer options, defaults to *False* for quizzes and to *True* for regular polls|
|shuffle_options|Boolean|Optional|Pass *True* if the poll options must be shown in random order|
|allow_adding_options|Boolean|Optional|Pass *True* if answer options can be added to the poll after creation; not supported for anonymous polls and quizzes|
|hide_results_until_closes|Boolean|Optional|Pass *True* if poll results must be shown only after the poll closes|
|members_only|Boolean|Optional|Pass *True* if voting is limited to users who have been members of the chat where the poll is being sent for more than 24 hours; for channel chats only|
|country_codes|Array of String|Optional|A JSON-serialized list of 0-12 two-letter [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2) country codes indicating the countries from which users can vote in the poll; for channel chats only. Use "FT" as a country code to allow users with anonymous numbers to vote. If omitted or empty, then users from any country can participate in the poll.|
|correct_option_ids|Array of Integer|Optional|A JSON-serialized list of monotonically increasing 0-based identifiers of the correct answer options, required for polls in quiz mode|
|explanation|String|Optional|Text that is shown when a user chooses an incorrect answer or taps on the lamp icon in a quiz-style poll, 0-200 characters with at most 2 line feeds after entities parsing|
|explanation_parse_mode|String|Optional|Mode for parsing entities in the explanation. See [formatting options](/bots/api/formatting.md) for more details.|
|explanation_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the poll explanation. It can be specified instead of *explanation_parse_mode*.|
|explanation_media|[InputPollMedia](/bots/api/types/inputpollmedia.md)|Optional|Media added to the quiz explanation|
|open_period|Integer|Optional|Amount of time in seconds the poll will be active after creation, 5-2628000. Can't be used together with *close_date*.|
|close_date|Integer|Optional|Point in time (Unix timestamp) when the poll will be automatically closed. Must be at least 5 and no more than 2628000 seconds in the future. Can't be used together with *open_period*.|
|is_closed|Boolean|Optional|Pass *True* if the poll needs to be immediately closed. This can be useful for poll preview.|
|description|String|Optional|Description of the poll to be sent, 0-1024 characters after entities parsing|
|description_parse_mode|String|Optional|Mode for parsing entities in the poll description. See [formatting options](/bots/api/formatting.md) for more details.|
|description_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the poll description, which can be specified instead of *description_parse_mode*|
|media|[InputPollMedia](/bots/api/types/inputpollmedia.md)|Optional|Media added to the poll description|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendrichmessage.md -->
# sendRichMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendRichMessage](/bots/api#sendrichmessage).

Use this method to send rich messages. If the message contains a block with a media element, then the bot must have the right to send the media to the chat. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent. The bot can send rich messages on behalf of a business account only if the corresponding user can send rich messages.|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|rich_message|[InputRichMessage](/bots/api/types/inputrichmessage.md)|Yes|The message to be sent|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendrichmessagedraft.md -->
# sendRichMessageDraft

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendRichMessageDraft](/bots/api#sendrichmessagedraft).

Use this method to stream a partial rich message to a user while the message is being generated. Note that the streamed draft is ephemeral and acts as a temporary 30-second preview - once the output is finalized, you **must** call [sendRichMessage](/bots/api/methods/sendrichmessage.md) with the complete message to persist it in the user's chat. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer|Yes|Unique identifier for the target private chat|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread|
|draft_id|Integer|Yes|Unique identifier of the message draft; must be non-zero. Changes to drafts with the same identifier are animated. Otherwise, the draft is replaced without animation.|
|rich_message|[InputRichMessage](/bots/api/types/inputrichmessage.md)|Yes|The partial message to be streamed. Direct upload of new files and explicit upload of files by a URL aren't supported.|
|can_stop|Boolean|Optional|Pass *True* to show the user a button to stop further drafts. The bot will receive an [Update](/bots/api/types/update.md) "stopped_message_generation" if the user presses the button.|
|keep_on_stop|Boolean|Optional|Pass *True* to keep the draft in the chat when the button is pressed. The draft will still disappear after a short time or if the bot sends a message. To fully preserve the partial draft, the bot should send it as a new message.|

<!-- hew:origin /bots/api/methods/sendsharedwidget.md -->
# sendSharedWidget

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendSharedWidget](/bots/api#sendsharedwidget).

Use this method to resend a shared widget created by the bot. Currently, in the production environment, widgets can be sent only to private chats, and sent widgets automatically have protected content and therefore can't be forwarded. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|widget_id|String|Yes|Unique identifier of the shared widget|
|chat_data|String|Optional|Data of the widget, which is specific to the message, 0-1024 bytes|
|caption|String|Optional|Widget caption, 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the widget caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the widget|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendsticker.md -->
# sendSticker

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendSticker](/bots/api#sendsticker).

Use this method to send static .WEBP, [animated](https://telegram.org/blog/animated-stickers) .TGS, or [video](https://telegram.org/blog/video-stickers-better-reactions) .WEBM stickers. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|sticker|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Sticker to send. Pass a file_id as String to send a file that exists on the Telegram servers (recommended), pass an HTTP URL as a String for Telegram to get a .WEBP sticker from the Internet, or upload a new .WEBP, .TGS, or .WEBM sticker using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files). Video and animated stickers can't be sent via an HTTP URL.|
|emoji|String|Optional|Emoji associated with the sticker; only for just uploaded stickers|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendvenue.md -->
# sendVenue

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendVenue](/bots/api#sendvenue).

Use this method to send information about a venue. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|latitude|Float|Yes|Latitude of the venue|
|longitude|Float|Yes|Longitude of the venue|
|title|String|Yes|Name of the venue|
|address|String|Yes|Address of the venue|
|foursquare_id|String|Optional|Foursquare identifier of the venue|
|foursquare_type|String|Optional|Foursquare type of the venue, if known. (For example, "arts_entertainment/default", "arts_entertainment/aquarium" or "food/icecream".)|
|google_place_id|String|Optional|Google Places identifier of the venue|
|google_place_type|String|Optional|Google Places type of the venue. (See [supported types](https://developers.google.com/places/web-service/supported_types).)|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendvideo.md -->
# sendVideo

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendVideo](/bots/api#sendvideo).

Use this method to send video files; Telegram clients support MPEG4 videos (other formats may be sent as [Document](/bots/api/types/document.md)). On success, the sent [Message](/bots/api/types/message.md) is returned. Bots can currently send video files of up to 50 MB in size; this limit may be changed in the future.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|video|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Video to send. Pass a file_id as String to send a video that exists on the Telegram servers (recommended), pass an HTTP URL as a String for Telegram to get a video from the Internet, or upload a new video using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files)|
|duration|Integer|Optional|Duration of sent video in seconds|
|width|Integer|Optional|Video width|
|height|Integer|Optional|Video height|
|thumbnail|[InputFile](/bots/api/types/inputfile.md) or String|Optional|Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|cover|[InputFile](/bots/api/types/inputfile.md) or String|Optional|Cover for the video in the message. Pass a file_id to send a file that exists on the Telegram servers (recommended), pass an HTTP URL for Telegram to get a file from the Internet, or pass "attach://&lt;file_attach_name&gt;" to upload a new one using multipart/form-data under &lt;file_attach_name&gt; name. [More information on Sending Files »](/bots/api.md#sending-files)|
|start_timestamp|Integer|Optional|Start timestamp for the video in the message|
|caption|String|Optional|Video caption (may also be used when resending videos by *file_id*), 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the video caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the message media|
|has_spoiler|Boolean|Optional|Pass *True* if the video needs to be covered with a spoiler animation|
|supports_streaming|Boolean|Optional|Pass *True* if the uploaded video is suitable for streaming|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendvideonote.md -->
# sendVideoNote

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendVideoNote](/bots/api#sendvideonote).

Use this method to send a rounded square MPEG4 video up to 1 minute long. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|video_note|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Video note to send. Pass a file_id as String to send a video note that exists on the Telegram servers (recommended) or upload a new video using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files). Sending video notes by a URL is currently unsupported.|
|duration|Integer|Optional|Duration of sent video in seconds|
|length|Integer|Optional|Video width and height, i.e. diameter of the video message|
|thumbnail|[InputFile](/bots/api/types/inputfile.md) or String|Optional|Thumbnail of the file sent; can be ignored if thumbnail generation for the file is supported server-side. The thumbnail should be in JPEG format and less than 200 kB in size. A thumbnail's width and height should not exceed 320. Ignored if the file is not uploaded using multipart/form-data. Thumbnails can't be reused and can only be uploaded as a new file, so you can pass "attach://&lt;file_attach_name&gt;" if the thumbnail was uploaded using multipart/form-data under &lt;file_attach_name&gt;. [More information on Sending Files »](/bots/api.md#sending-files)|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendvoice.md -->
# sendVoice

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendVoice](/bots/api#sendvoice).

Use this method to send audio files, if you want Telegram clients to display the file as a playable voice message. For this to work, your audio must be in an .OGG file encoded with OPUS, or in .MP3 format, or in .M4A format (other formats may be sent as [Audio](/bots/api/types/audio.md) or [Document](/bots/api/types/document.md)). On success, the sent [Message](/bots/api/types/message.md) is returned. Bots can currently send voice messages of up to 50 MB in size; this limit may be changed in the future.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be sent|
|chat_id|Integer or String|Optional|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`; required unless the message is sent as an ephemeral reply to a callback query|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|direct_messages_topic_id|Integer|Optional|Identifier of the direct messages topic to which the message will be sent; required if the message is sent to a direct messages chat|
|ephemeral_message_parameters|[EphemeralMessageParameters](/bots/api/types/ephemeralmessageparameters.md)|Optional|A JSON-serialized object containing the parameters of the ephemeral message to send|
|voice|[InputFile](/bots/api/types/inputfile.md) or String|Yes|Audio file to send. Pass a file_id as String to send a file that exists on the Telegram servers (recommended), pass an HTTP URL as a String for Telegram to get a file from the Internet, or upload a new one using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files)|
|caption|String|Optional|Voice message caption, 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the voice message caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|duration|Integer|Optional|Duration of the voice message in seconds|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|suggested_post_parameters|[SuggestedPostParameters](/bots/api/types/suggestedpostparameters.md)|Optional|A JSON-serialized object containing the parameters of the suggested post to send; for direct messages chats only. If the message is sent as a reply to another suggested post, then that suggested post is automatically declined.|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/sendwidget.md -->
# sendWidget

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [sendWidget](/bots/api#sendwidget).

Use this method to send a message with an [HTML widget](/bots/widgets.md). Currently, in the production environment, widgets can be sent only to private chats, and sent widgets automatically have protected content and therefore can't be forwarded. On success, the sent [Message](/bots/api/types/message.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|message_thread_id|Integer|Optional|Unique identifier for the target message thread (topic) of a forum; for forum supergroups and private chats of bots with forum topic mode enabled only|
|html|String|Yes|HTML code of the widget, 1-32768 bytes. The code must not exceed 4096 bytes when compressed by zlib with the maximum compression level.|
|width|Integer|Optional|Width of the widget in logical pixels; omit if the widget must occupy the whole width of the message bubble. The width is clamped by the app to the range from 200 to the maximum width of the message bubble.|
|height|Integer|Optional|Height of the widget in logical pixels; omit if the height of the widget isn't fixed. The height is clamped by the app to the range 50-600.|
|public_data|String|Optional|Public data of the widget, 0-1024 bytes, which will be available wherever the widget is shown. If the widget is shared, then all messages with it will have the same public data.|
|chat_data|String|Optional|Data of the widget, which is specific to the message, 0-1024 bytes|
|caption|String|Optional|Widget caption, 0-1024 characters after entities parsing|
|parse_mode|String|Optional|Mode for parsing entities in the widget caption. See [formatting options](/bots/api/formatting.md) for more details.|
|caption_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the caption, which can be specified instead of *parse_mode*|
|show_caption_above_media|Boolean|Optional|Pass *True* if the caption must be shown above the widget|
|allow_queries|Boolean|Optional|Pass *True* to allow the widget to send queries to the bot|
|is_shared|Boolean|Optional|Pass *True* to create a shared widget, which can be sent again using the method [sendSharedWidget](/bots/api/methods/sendsharedwidget.md)|
|disable_notification|Boolean|Optional|Sends the message [silently](https://telegram.org/blog/channels-2-0#silent-messages). Users will receive a notification with no sound.|
|protect_content|Boolean|Optional|Protects the contents of the sent message from forwarding and saving|
|allow_paid_broadcast|Boolean|Optional|Pass *True* to allow up to 1000 messages per second, ignoring [broadcasting limits](/bots/faq.md#how-can-i-message-all-of-my-bot-39s-subscribers-at-once) for a fee of 0.1 Telegram Stars per message. The relevant Stars will be withdrawn from the bot's balance.|
|message_effect_id|String|Optional|Unique identifier of the message effect to be added to the message; for private chats only|
|reply_parameters|[ReplyParameters](/bots/api/types/replyparameters.md)|Optional|Description of the message to reply to|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md) or [ReplyKeyboardMarkup](/bots/api/types/replykeyboardmarkup.md) or [ReplyKeyboardRemove](/bots/api/types/replykeyboardremove.md) or [ForceReply](/bots/api/types/forcereply.md)|Optional|Additional interface options. A JSON-serialized object for an [inline keyboard](/bots/features.md#inline-keyboards), [custom reply keyboard](/bots/features.md#keyboards), instructions to remove a reply keyboard or to force a reply from the user.|

<!-- hew:origin /bots/api/methods/setbusinessaccountbio.md -->
# setBusinessAccountBio

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setBusinessAccountBio](/bots/api#setbusinessaccountbio).

Changes the bio of a managed business account. Requires the *can_edit_bio* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|bio|String|Optional|The new value of the bio for the business account; 0-140 characters|

<!-- hew:origin /bots/api/methods/setbusinessaccountgiftsettings.md -->
# setBusinessAccountGiftSettings

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setBusinessAccountGiftSettings](/bots/api#setbusinessaccountgiftsettings).

Changes the privacy settings pertaining to incoming gifts in a managed business account. Requires the *can_change_gift_settings* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|show_gift_button|Boolean|Yes|Pass *True* if a button for sending a gift to the user or by the business account must always be shown in the input field|
|accepted_gift_types|[AcceptedGiftTypes](/bots/api/types/acceptedgifttypes.md)|Yes|Types of gifts accepted by the business account|

<!-- hew:origin /bots/api/methods/setbusinessaccountname.md -->
# setBusinessAccountName

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setBusinessAccountName](/bots/api#setbusinessaccountname).

Changes the first and last name of a managed business account. Requires the *can_edit_name* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|first_name|String|Yes|The new value of the first name for the business account; 1-64 characters|
|last_name|String|Optional|The new value of the last name for the business account; 0-64 characters|

<!-- hew:origin /bots/api/methods/setbusinessaccountprofilephoto.md -->
# setBusinessAccountProfilePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setBusinessAccountProfilePhoto](/bots/api#setbusinessaccountprofilephoto).

Changes the profile photo of a managed business account. Requires the *can_edit_profile_photo* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|photo|[InputProfilePhoto](/bots/api/types/inputprofilephoto.md)|Yes|The new profile photo to set|
|is_public|Boolean|Optional|Pass *True* to set the public photo, which will be visible even if the main photo is hidden by the business account's privacy settings. An account can have only one public photo.|

<!-- hew:origin /bots/api/methods/setbusinessaccountusername.md -->
# setBusinessAccountUsername

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setBusinessAccountUsername](/bots/api#setbusinessaccountusername).

Changes the username of a managed business account. Requires the *can_edit_username* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|username|String|Optional|The new value of the username for the business account; 0-32 characters|

<!-- hew:origin /bots/api/methods/setchatadministratorcustomtitle.md -->
# setChatAdministratorCustomTitle

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setChatAdministratorCustomTitle](/bots/api#setchatadministratorcustomtitle).

Use this method to set a custom title for an administrator in a supergroup promoted by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|
|custom_title|String|Yes|New custom title for the administrator; 0-16 characters, emoji are not allowed|

<!-- hew:origin /bots/api/methods/setchatdescription.md -->
# setChatDescription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setChatDescription](/bots/api#setchatdescription).

Use this method to change the description of a group, a supergroup or a channel. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|description|String|Optional|New chat description, 0-255 characters|

<!-- hew:origin /bots/api/methods/setchatmembertag.md -->
# setChatMemberTag

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setChatMemberTag](/bots/api#setchatmembertag).

Use this method to set a tag for a regular member in a group or a supergroup. The bot must be an administrator in the chat for this to work and must have the *can_manage_tags* administrator right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|
|tag|String|Optional|New tag for the member; 0-16 characters, emoji are not allowed|

<!-- hew:origin /bots/api/methods/setchatmenubutton.md -->
# setChatMenuButton

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setChatMenuButton](/bots/api#setchatmenubutton).

Use this method to change the bot's menu button in a private chat, or the default menu button. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer|Optional|Unique identifier for the target private chat. If not specified, the bot's default menu button will be changed.|
|menu_button|[MenuButton](/bots/api/types/menubutton.md)|Optional|A JSON-serialized object for the bot's new menu button. Defaults to [MenuButtonDefault](/bots/api/types/menubuttondefault.md).|

<!-- hew:origin /bots/api/methods/setchatpermissions.md -->
# setChatPermissions

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setChatPermissions](/bots/api#setchatpermissions).

Use this method to set default chat permissions for all members. The bot must be an administrator in the group or a supergroup for this to work and must have the *can_restrict_members* administrator right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|permissions|[ChatPermissions](/bots/api/types/chatpermissions.md)|Yes|A JSON-serialized object for new default chat permissions|
|use_independent_chat_permissions|Boolean|Optional|Pass *True* if chat permissions are set independently. Otherwise, the *can_send_other_messages* and *can_add_web_page_previews* permissions will imply the *can_send_messages*, *can_send_audios*, *can_send_documents*, *can_send_photos*, *can_send_videos*, *can_send_video_notes*, and *can_send_voice_notes* permissions; the *can_send_polls* permission will imply the *can_send_messages* permission.|

<!-- hew:origin /bots/api/methods/setchatphoto.md -->
# setChatPhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setChatPhoto](/bots/api#setchatphoto).

Use this method to set a new profile photo for the chat. Photos can't be changed for private chats. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|photo|[InputFile](/bots/api/types/inputfile.md)|Yes|New chat photo, uploaded using multipart/form-data|

<!-- hew:origin /bots/api/methods/setchatstickerset.md -->
# setChatStickerSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setChatStickerSet](/bots/api#setchatstickerset).

Use this method to set a new group sticker set for a supergroup. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Use the field *can_set_sticker_set* optionally returned in [getChat](/bots/api/methods/getchat.md) requests to check if the bot can use this method. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|sticker_set_name|String|Yes|Name of the sticker set to be set as the group sticker set|

<!-- hew:origin /bots/api/methods/setchattitle.md -->
# setChatTitle

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setChatTitle](/bots/api#setchattitle).

Use this method to change the title of a chat. Titles can't be changed for private chats. The bot must be an administrator in the chat for this to work and must have the appropriate administrator rights. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|title|String|Yes|New chat title, 1-128 characters|

<!-- hew:origin /bots/api/methods/setcustomemojistickersetthumbnail.md -->
# setCustomEmojiStickerSetThumbnail

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setCustomEmojiStickerSetThumbnail](/bots/api#setcustomemojistickersetthumbnail).

Use this method to set the thumbnail of a custom emoji sticker set. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|name|String|Yes|Sticker set name|
|custom_emoji_id|String|Optional|Custom emoji identifier of a sticker from the sticker set; pass an empty string to drop the thumbnail and use the first sticker as the thumbnail|

<!-- hew:origin /bots/api/methods/setgamescore.md -->
# setGameScore

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setGameScore](/bots/api#setgamescore).

Use this method to set the score of the specified user in a game message. On success, if the message is not an inline message, the [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned. Returns an error if the new score is not greater than the user's current score in the chat and *force* is *False*.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier|
|score|Integer|Yes|New score, must be non-negative|
|force|Boolean|Optional|Pass *True* if the high score is allowed to decrease. This can be useful when fixing mistakes or banning cheaters.|
|disable_edit_message|Boolean|Optional|Pass *True* if the game message should not be automatically edited to include the current scoreboard|
|chat_id|Integer|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the sent message.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|

<!-- hew:origin /bots/api/methods/setmanagedbotaccesssettings.md -->
# setManagedBotAccessSettings

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setManagedBotAccessSettings](/bots/api#setmanagedbotaccesssettings).

Use this method to change the access settings of a managed bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier of the managed bot whose access settings will be changed|
|is_access_restricted|Boolean|Yes|Pass *True* if only selected users can access the bot. The bot's owner can always access it.|
|added_user_ids|Array of Integer|Optional|A JSON-serialized list of up to 10 identifiers of users who will have access to the bot in addition to its owner. Ignored if *is_access_restricted* is *False*.|

<!-- hew:origin /bots/api/methods/setmessagereaction.md -->
# setMessageReaction

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setMessageReaction](/bots/api#setmessagereaction).

Use this method to change the chosen reactions on a message. Service messages of some types can't be reacted to. Automatically forwarded messages from a channel to its discussion group have the same available reactions as messages in the channel. Bots can't use paid reactions. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_id|Integer|Yes|Identifier of the target message. If the message belongs to a media group, the reaction is set to the first non-deleted message in the group instead.|
|reaction|Array of [ReactionType](/bots/api/types/reactiontype.md)|Optional|A JSON-serialized list of reaction types to set on the message. Currently, as non-premium users, bots can set up to one reaction per message. A custom emoji reaction can be used if it is either already present on the message or explicitly allowed by chat administrators. Paid reactions can't be used by bots.|
|is_big|Boolean|Optional|Pass *True* to set the reaction with a big animation|

<!-- hew:origin /bots/api/methods/setmycommands.md -->
# setMyCommands

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setMyCommands](/bots/api#setmycommands).

Use this method to change the list of the bot's commands. See [this manual](/bots/features.md#commands) for more details about bot commands. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|commands|Array of [BotCommand](/bots/api/types/botcommand.md)|Yes|A JSON-serialized list of bot commands to be set as the list of the bot's commands. At most 100 commands can be specified.|
|scope|[BotCommandScope](/bots/api/types/botcommandscope.md)|Optional|A JSON-serialized object, describing scope of users for which the commands are relevant. Defaults to [BotCommandScopeDefault](/bots/api/types/botcommandscopedefault.md).|
|language_code|String|Optional|A two-letter ISO 639-1 language code. If empty, commands will be applied to all users from the given scope, for whose language there are no dedicated commands.|

<!-- hew:origin /bots/api/methods/setmydefaultadministratorrights.md -->
# setMyDefaultAdministratorRights

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setMyDefaultAdministratorRights](/bots/api#setmydefaultadministratorrights).

Use this method to change the default administrator rights requested by the bot when it's added as an administrator to groups or channels. These rights will be suggested to users, but they are free to modify the list before adding the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|rights|[ChatAdministratorRights](/bots/api/types/chatadministratorrights.md)|Optional|A JSON-serialized object describing new default administrator rights. If not specified, the default administrator rights will be cleared.|
|for_channels|Boolean|Optional|Pass *True* to change the default administrator rights of the bot in channels. Otherwise, the default administrator rights of the bot for groups and supergroups will be changed.|

<!-- hew:origin /bots/api/methods/setmydescription.md -->
# setMyDescription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setMyDescription](/bots/api#setmydescription).

Use this method to change the bot's description, which is shown in the chat with the bot if the chat is empty. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|description|String|Optional|New bot description; 0-512 characters. Pass an empty string to remove the dedicated description for the given language.|
|language_code|String|Optional|A two-letter ISO 639-1 language code. If empty, the description will be applied to all users for whose language there is no dedicated description.|

<!-- hew:origin /bots/api/methods/setmyname.md -->
# setMyName

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setMyName](/bots/api#setmyname).

Use this method to change the bot's name. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|name|String|Optional|New bot name; 0-64 characters. Pass an empty string to remove the dedicated name for the given language.|
|language_code|String|Optional|A two-letter ISO 639-1 language code. If empty, the name will be shown to all users for whose language there is no dedicated name.|

<!-- hew:origin /bots/api/methods/setmyprofilephoto.md -->
# setMyProfilePhoto

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setMyProfilePhoto](/bots/api#setmyprofilephoto).

Changes the profile photo of the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|photo|[InputProfilePhoto](/bots/api/types/inputprofilephoto.md)|Yes|The new profile photo to set|

<!-- hew:origin /bots/api/methods/setmysettings.md -->
# setMySettings

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setMySettings](/bots/api#setmysettings).

Use this method to change the settings of the bot. Settings that aren't specified remain unchanged. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|supports_inline_queries|Boolean|Optional|Pass *True* to enable [inline mode](/bots/api.md#inline-mode) for the bot or *False* to disable it|
|inline_query_placeholder|String|Optional|New placeholder for inline queries, which is shown in the input field after the bot's username. Pass an empty string to use the default placeholder.|
|needs_inline_query_location|Boolean|Optional|Pass *True* to request the location of the user with every inline query to the bot or *False* to stop requesting it|
|inline_feedback_share_denominator|Integer|Optional|Denominator of the share of [chosen inline results](/bots/api/types/choseninlineresult.md) received by the bot; the bot receives 1 out of *inline_feedback_share_denominator* chosen results. Must be one of 1, 10, 100, or 1000. Pass 0 to stop receiving chosen inline results.|
|can_join_groups|Boolean|Optional|Pass *True* to allow adding the bot to groups or *False* to disallow it|
|can_read_all_group_messages|Boolean|Optional|Pass *True* to disable [privacy mode](/bots/features.md#privacy-mode) for the bot or *False* to enable it|
|can_connect_to_business|Boolean|Optional|Pass *True* to allow connecting the bot to user accounts to manage them or *False* to disallow it|
|can_manage_bots|Boolean|Optional|Pass *True* to allow creating other bots that will be controlled by the bot or *False* to disallow it|
|supports_guest_queries|Boolean|Optional|Pass *True* to allow guest queries to the bot from chats it isn't a member of or *False* to disallow them|
|supports_join_request_queries|Boolean|Optional|Pass *True* to allow assigning the bot to process join request queries or *False* to disallow it|
|has_topics_enabled|Boolean|Optional|Pass *True* to enable forum topic mode in private chats with the bot or *False* to disable it|
|allows_users_to_create_topics|Boolean|Optional|Pass *True* to allow users to create and delete topics in private chats with the bot or *False* to disallow it|
|has_topic_sidebar|Boolean|Optional|Pass *True* to show topics in private chats with the bot in a sidebar or *False* to stop showing them in a sidebar|
|can_communicate_with_bots|Boolean|Optional|Pass *True* to allow the bot to communicate with other bots in groups, private chats, and through business accounts or *False* to disallow it|
|callback_query_mode|String|Optional|Mode in which the bot receives [callback queries](/bots/api/types/callbackquery.md) from buttons in messages sent by the bot. Must be one of "default" (the field *message* is always used and contains an [InaccessibleMessage](/bots/api/types/inaccessiblemessage.md) if the message is inaccessible to the bot), "auto" (the field *inline_message_id* is used instead of the field *message* if the message is inaccessible to the bot; the field *message* can still contain an inaccessible message if the message has just been deleted), or "inline" (the field *inline_message_id* is always used instead of the field *message*).|

<!-- hew:origin /bots/api/methods/setmyshortdescription.md -->
# setMyShortDescription

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setMyShortDescription](/bots/api#setmyshortdescription).

Use this method to change the bot's short description, which is shown on the bot's profile page and is sent together with the link when users share the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|short_description|String|Optional|New short description for the bot; 0-120 characters. Pass an empty string to remove the dedicated short description for the given language.|
|language_code|String|Optional|A two-letter ISO 639-1 language code. If empty, the short description will be applied to all users for whose language there is no dedicated short description.|

<!-- hew:origin /bots/api/methods/setpassportdataerrors.md -->
# setPassportDataErrors

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setPassportDataErrors](/bots/api#setpassportdataerrors).

Informs a user that some of the Telegram Passport elements they provided contain errors. The user will not be able to re-submit their Passport to you until the errors are fixed (the contents of the field for which you returned the error must change). Returns *True* on success.

Use this if the data submitted by the user doesn't satisfy the standards your service requires for any reason. For example, if a birthday date seems invalid, a submitted document is blurry, a scan shows evidence of tampering, etc. Supply some details in the error message to make sure the user knows how to correct the issues.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier|
|errors|Array of [PassportElementError](/bots/api/types/passportelementerror.md)|Yes|A JSON-serialized Array describing the errors|

<!-- hew:origin /bots/api/methods/setstickeremojilist.md -->
# setStickerEmojiList

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setStickerEmojiList](/bots/api#setstickeremojilist).

Use this method to change the list of emoji assigned to a regular or custom emoji sticker. The sticker must belong to a sticker set created by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|sticker|String|Yes|File identifier of the sticker|
|emoji_list|Array of String|Yes|A JSON-serialized list of 1-20 emoji associated with the sticker|

<!-- hew:origin /bots/api/methods/setstickerkeywords.md -->
# setStickerKeywords

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setStickerKeywords](/bots/api#setstickerkeywords).

Use this method to change search keywords assigned to a regular or custom emoji sticker. The sticker must belong to a sticker set created by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|sticker|String|Yes|File identifier of the sticker|
|keywords|Array of String|Optional|A JSON-serialized list of 0-20 search keywords for the sticker with a total length of up to 64 characters|

<!-- hew:origin /bots/api/methods/setstickermaskposition.md -->
# setStickerMaskPosition

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setStickerMaskPosition](/bots/api#setstickermaskposition).

Use this method to change the [mask position](/bots/api/types/maskposition.md) of a mask sticker. The sticker must belong to a sticker set that was created by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|sticker|String|Yes|File identifier of the sticker|
|mask_position|[MaskPosition](/bots/api/types/maskposition.md)|Optional|A JSON-serialized object with the position where the mask should be placed on faces. Omit the parameter to remove the mask position.|

<!-- hew:origin /bots/api/methods/setstickerpositioninset.md -->
# setStickerPositionInSet

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setStickerPositionInSet](/bots/api#setstickerpositioninset).

Use this method to move a sticker in a set created by the bot to a specific position. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|sticker|String|Yes|File identifier of the sticker|
|position|Integer|Yes|New sticker position in the set, zero-based|

<!-- hew:origin /bots/api/methods/setstickersetthumbnail.md -->
# setStickerSetThumbnail

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setStickerSetThumbnail](/bots/api#setstickersetthumbnail).

Use this method to set the thumbnail of a regular or mask sticker set. The format of the thumbnail file must match the format of the stickers in the set. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|name|String|Yes|Sticker set name|
|user_id|Integer|Yes|User identifier of the sticker set owner|
|thumbnail|[InputFile](/bots/api/types/inputfile.md) or String|Optional|A **.WEBP** or **.PNG** image with the thumbnail, must be up to 128 kilobytes in size and have a width and height of exactly 100px, or a **.TGS** animation with a thumbnail up to 32 kilobytes in size (see [https://core.telegram.org/stickers#animation-requirements](/stickers.md#animation-requirements) for animated sticker technical requirements), or a **.WEBM** video with the thumbnail up to 32 kilobytes in size; see [https://core.telegram.org/stickers#video-requirements](/stickers.md#video-requirements) for video sticker technical requirements. Pass a *file_id* as a String to send a file that already exists on the Telegram servers, pass an HTTP URL as a String for Telegram to get a file from the Internet, or upload a new one using multipart/form-data. [More information on Sending Files »](/bots/api.md#sending-files). Animated and video sticker set thumbnails can't be uploaded via HTTP URL. If omitted, then the thumbnail is dropped and the first sticker is used as the thumbnail.|
|format|String|Yes|Format of the thumbnail, must be one of "static" for a **.WEBP** or **.PNG** image, "animated" for a **.TGS** animation, or "video" for a **.WEBM** video|

<!-- hew:origin /bots/api/methods/setstickersettitle.md -->
# setStickerSetTitle

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setStickerSetTitle](/bots/api#setstickersettitle).

Use this method to set the title of a created sticker set. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|name|String|Yes|Sticker set name|
|title|String|Yes|Sticker set title, 1-64 characters|

<!-- hew:origin /bots/api/methods/setuseremojistatus.md -->
# setUserEmojiStatus

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setUserEmojiStatus](/bots/api#setuseremojistatus).

Changes the emoji status for a given user that previously allowed the bot to manage their emoji status via the Mini App method [requestEmojiStatusAccess](/bots/webapps.md#initializing-mini-apps). Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the target user|
|emoji_status_custom_emoji_id|String|Optional|Custom emoji identifier of the emoji status to set. Pass an empty string to remove the status.|
|emoji_status_expiration_date|Integer|Optional|Expiration date of the emoji status, if any|

<!-- hew:origin /bots/api/methods/setwebhook.md -->
# setWebhook

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [setWebhook](/bots/api#setwebhook).

Use this method to specify a URL and receive incoming updates via an outgoing webhook. Whenever there is an update for the bot, we will send an HTTPS POST request to the specified URL, containing a JSON-serialized [Update](/bots/api/types/update.md). In case of an unsuccessful request (a request with response [HTTP status code](https://en.wikipedia.org/wiki/List_of_HTTP_status_codes) different from `2XY`), we will repeat the request and give up after a reasonable number of attempts. Returns *True* on success.

If you'd like to make sure that the webhook was set by you, you can specify secret data in the parameter *secret_token*. If specified, the request will contain a header "X-Telegram-Bot-Api-Secret-Token" with the secret token as content.

|Parameter|Type|Required|Description|
|-----------|
|url|String|Yes|HTTPS URL to send updates to. Use an empty string to remove webhook integration.|
|certificate|[InputFile](/bots/api/types/inputfile.md)|Optional|Upload your public key certificate so that the root certificate in use can be checked. See our [self-signed guide](/bots/self-signed.md) for details.|
|ip_address|String|Optional|The fixed IP address which will be used to send webhook requests instead of the IP address resolved through DNS|
|max_connections|Integer|Optional|The maximum allowed number of simultaneous HTTPS connections to the webhook for update delivery, 1-100. Defaults to *40*. Use lower values to limit the load on your bot's server, and higher values to increase your bot's throughput.|
|allowed_updates|Array of String|Optional|A JSON-serialized list of the update types you want your bot to receive. For example, specify `["message", "edited_channel_post", "callback_query"]` to only receive updates of these types. See [Update](/bots/api/types/update.md) for a complete list of available update types. Specify an empty list to receive all update types except *chat_member*, *message_reaction*, and *message_reaction_count* (default). If not specified, the previous setting will be used. \
Please note that this parameter doesn't affect updates created before the call to setWebhook, so unwanted updates may be received for a short period of time.|
|drop_pending_updates|Boolean|Optional|Pass *True* to drop all pending updates|
|secret_token|String|Optional|A secret token to be sent in a header "X-Telegram-Bot-Api-Secret-Token" in every webhook request, 1-256 characters. Only characters `A-Z`, `a-z`, `0-9`, `_` and `-` are allowed. The header is useful to ensure that the request comes from a webhook set by you.|

>**Notes**
**1.** You will not be able to receive updates using [getUpdates](/bots/api/methods/getupdates.md) for as long as an outgoing webhook is set up.
**2.** To use a self-signed certificate, you need to upload your [public key certificate](/bots/self-signed.md) using the *certificate* parameter. Please upload it as InputFile; sending a String will not work.
**3.** Ports currently supported *for webhooks*: **443, 80, 88, 8443**.

>If you're having any trouble setting up webhooks, please check out this [amazing guide to webhooks](/bots/webhooks.md).

<!-- hew:origin /bots/api/methods/stopmessagelivelocation.md -->
# stopMessageLiveLocation

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [stopMessageLiveLocation](/bots/api#stopmessagelivelocation).

Use this method to stop updating a live location message before *live_period* expires. On success, if the message is not an inline message, the edited [Message](/bots/api/types/message.md) is returned; otherwise, *True* is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message to be edited was sent|
|chat_id|Integer or String|Optional|Required if *inline_message_id* is not specified. Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`.|
|message_id|Integer|Optional|Required if *inline_message_id* is not specified. Identifier of the message with live location to stop.|
|inline_message_id|String|Optional|Required if *chat_id* and *message_id* are not specified. Identifier of the inline message.|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for a new [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/stoppoll.md -->
# stopPoll

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [stopPoll](/bots/api#stoppoll).

Use this method to stop a poll which was sent by the bot. On success, the stopped [Poll](/bots/api/types/poll.md) is returned.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message to be edited was sent|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`|
|message_id|Integer|Yes|Identifier of the original message with the poll|
|reply_markup|[InlineKeyboardMarkup](/bots/api/types/inlinekeyboardmarkup.md)|Optional|A JSON-serialized object for a new message [inline keyboard](/bots/features.md#inline-keyboards)|

<!-- hew:origin /bots/api/methods/transferbusinessaccountstars.md -->
# transferBusinessAccountStars

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [transferBusinessAccountStars](/bots/api#transferbusinessaccountstars).

Transfers Telegram Stars from the business account balance to the bot's balance. Requires the *can_transfer_stars* business bot right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|star_count|Integer|Yes|Number of Telegram Stars to transfer; 1-10000|

<!-- hew:origin /bots/api/methods/transfergift.md -->
# transferGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [transferGift](/bots/api#transfergift).

Transfers an owned unique gift to another user. Requires the *can_transfer_and_upgrade_gifts* business bot right. Requires the *can_transfer_stars* business bot right if the transfer is paid. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|owned_gift_id|String|Yes|Unique identifier of the unique gift that should be transferred|
|new_owner_chat_id|Integer|Yes|Unique identifier of the chat which will own the gift. The chat must have been active in the last 24 hours.|
|star_count|Integer|Optional|The amount of Telegram Stars that will be paid for the transfer from the business account balance. If positive, then the *can_transfer_stars* business bot right is required.|

<!-- hew:origin /bots/api/methods/unbanchatmember.md -->
# unbanChatMember

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [unbanChatMember](/bots/api#unbanchatmember).

Use this method to unban a previously banned user in a supergroup or channel. The user will **not** return to the group or channel automatically, but will be able to join via link, etc. The bot must be an administrator for this to work. By default, this method guarantees that after the call the user is not a member of the chat, but will be able to join it. So if the user is a member of the chat they will also be **removed** from the chat. If you don't want this, use the parameter *only_if_banned*. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target group or username of the target supergroup or channel in the format `@username`|
|user_id|Integer|Yes|Unique identifier of the target user|
|only_if_banned|Boolean|Optional|Do nothing if the user is not banned|

<!-- hew:origin /bots/api/methods/unbanchatsenderchat.md -->
# unbanChatSenderChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [unbanChatSenderChat](/bots/api#unbanchatsenderchat).

Use this method to unban a previously banned channel chat in a supergroup or channel. The bot must be an administrator for this to work and must have the appropriate administrator rights. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|sender_chat_id|Integer|Yes|Unique identifier of the target sender chat|

<!-- hew:origin /bots/api/methods/unhidegeneralforumtopic.md -->
# unhideGeneralForumTopic

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [unhideGeneralForumTopic](/bots/api#unhidegeneralforumtopic).

Use this method to unhide the 'General' topic in a forum supergroup chat. The bot must be an administrator in the chat for this to work and must have the *can_manage_topics* administrator right. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|

<!-- hew:origin /bots/api/methods/unpinallchatmessages.md -->
# unpinAllChatMessages

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [unpinAllChatMessages](/bots/api#unpinallchatmessages).

Use this method to clear the list of pinned messages in a chat. In private chats and channel direct messages chats, no additional rights are required to unpin all pinned messages. Conversely, the bot must be an administrator with the 'can_pin_messages' right or the 'can_edit_messages' right to unpin all pinned messages in groups and channels respectively. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|

<!-- hew:origin /bots/api/methods/unpinallforumtopicmessages.md -->
# unpinAllForumTopicMessages

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [unpinAllForumTopicMessages](/bots/api#unpinallforumtopicmessages).

Use this method to clear the list of pinned messages in a forum topic in a forum supergroup chat or a private chat with a user. In the case of a supergroup chat the bot must be an administrator in the chat for this to work and must have the *can_pin_messages* administrator right in the supergroup. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|
|message_thread_id|Integer|Yes|Unique identifier for the target message thread of the forum topic|

<!-- hew:origin /bots/api/methods/unpinallgeneralforumtopicmessages.md -->
# unpinAllGeneralForumTopicMessages

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [unpinAllGeneralForumTopicMessages](/bots/api#unpinallgeneralforumtopicmessages).

Use this method to clear the list of pinned messages in a General forum topic. The bot must be an administrator in the chat for this to work and must have the *can_pin_messages* administrator right in the supergroup. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target supergroup in the format `@username`|

<!-- hew:origin /bots/api/methods/unpinchatmessage.md -->
# unpinChatMessage

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [unpinChatMessage](/bots/api#unpinchatmessage).

Use this method to remove a message from the list of pinned messages in a chat. In private chats and channel direct messages chats, all messages can be unpinned. Conversely, the bot must be an administrator with the 'can_pin_messages' right or the 'can_edit_messages' right to unpin messages in groups and channels respectively. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Optional|Unique identifier of the business connection on behalf of which the message will be unpinned|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target channel in the format `@username`|
|message_id|Integer|Optional|Identifier of the message to unpin. Required if *business_connection_id* is specified. If not specified, the most recent pinned message (by sending date) will be unpinned.|

<!-- hew:origin /bots/api/methods/upgradegift.md -->
# upgradeGift

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [upgradeGift](/bots/api#upgradegift).

Upgrades a given regular gift to a unique gift. Requires the *can_transfer_and_upgrade_gifts* business bot right. Additionally requires the *can_transfer_stars* business bot right if the upgrade is paid. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|business_connection_id|String|Yes|Unique identifier of the business connection|
|owned_gift_id|String|Yes|Unique identifier of the regular gift that should be upgraded to a unique one|
|keep_original_details|Boolean|Optional|Pass *True* to keep the original gift text, sender and receiver in the upgraded gift|
|star_count|Integer|Optional|The amount of Telegram Stars that will be paid for the upgrade from the business account balance. If `gift.prepaid_upgrade_star_count > 0`, then pass 0; otherwise, the *can_transfer_stars* business bot right is required and `gift.upgrade_star_count` must be passed.|

<!-- hew:origin /bots/api/methods/uploadstickerfile.md -->
# uploadStickerFile

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [uploadStickerFile](/bots/api#uploadstickerfile).

Use this method to upload a file with a sticker for later use in the [createNewStickerSet](/bots/api/methods/createnewstickerset.md), [addStickerToSet](/bots/api/methods/addstickertoset.md), or [replaceStickerInSet](/bots/api/methods/replacestickerinset.md) methods (the file can be used multiple times). Returns the uploaded [File](/bots/api/types/file.md) on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|User identifier of sticker file owner|
|sticker|[InputFile](/bots/api/types/inputfile.md)|Yes|A file with the sticker in .WEBP, .PNG, .TGS, or .WEBM format. See [https://core.telegram.org/stickers](/stickers.md) for technical requirements. [More information on Sending Files »](/bots/api.md#sending-files)|
|sticker_format|String|Yes|Format of the sticker, must be one of "static", "animated", "video"|

<!-- hew:origin /bots/api/methods/verifychat.md -->
# verifyChat

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [verifyChat](/bots/api#verifychat).

Verifies a chat [on behalf of the organization](https://telegram.org/verify#third-party-verification) which is represented by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|chat_id|Integer or String|Yes|Unique identifier for the target chat or username of the target bot, supergroup, or channel in the format `@username`. Channel direct messages chats can't be verified.|
|custom_description|String|Optional|Custom description for the verification; 0-70 characters. Must be empty if the organization isn't allowed to provide a custom verification description.|
|custom_description_parse_mode|String|Optional|Mode for parsing entities in the custom description. See [formatting options](/bots/api/formatting.md) for more details. Only "text_link" entities are supported.|
|custom_description_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the custom description, which can be specified instead of *custom_description_parse_mode*. Only "text_link" entities are supported.|

<!-- hew:origin /bots/api/methods/verifyuser.md -->
# verifyUser

> Part of the [Telegram Bot API](/bots/api.md). Canonical location: [verifyUser](/bots/api#verifyuser).

Verifies a user [on behalf of the organization](https://telegram.org/verify#third-party-verification) which is represented by the bot. Returns *True* on success.

|Parameter|Type|Required|Description|
|-----------|
|user_id|Integer|Yes|Unique identifier of the target user|
|custom_description|String|Optional|Custom description for the verification; 0-70 characters. Must be empty if the organization isn't allowed to provide a custom verification description.|
|custom_description_parse_mode|String|Optional|Mode for parsing entities in the custom description. See [formatting options](/bots/api/formatting.md) for more details. Only "text_link" entities are supported.|
|custom_description_entities|Array of [MessageEntity](/bots/api/types/messageentity.md)|Optional|A JSON-serialized list of special entities that appear in the custom description, which can be specified instead of *custom_description_parse_mode*. Only "text_link" entities are supported.|
