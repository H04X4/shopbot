// Package texts contains every message the bot sends (HTML parse mode).
// Edit the wording here: nothing else in the code depends on it.
package texts

import (
	"fmt"
	"html"
	"strconv"
	"strings"
	"time"

	"shopbot/pkg/contracts"
)

type Texts struct {
	loc      *time.Location
	tzLabel  string
	shopName string
}

func New(loc *time.Location, tzLabel, shopName string) *Texts {
	return &Texts{loc: loc, tzLabel: tzLabel, shopName: shopName}
}

// ---------------------------------------------------------------- client ---

func (t *Texts) Welcome(firstName string) string {
	name := esc(firstName)
	if name == "" {
		name = "покупатель"
	}
	return fmt.Sprintf(`Здравствуйте, %s!

Добро пожаловать в <b>%s</b>.
Откройте каталог, соберите корзину и оформите заказ — реквизиты для оплаты придут сюда, в чат.

Если появятся вопросы — просто напишите сообщение, менеджер ответит здесь же.`, name, esc(t.shopName))
}

func (t *Texts) ClientOrderCreated(o contracts.Order) string {
	delivery := ""
	if d := o.Delivery; d != nil {
		delivery = fmt.Sprintf("Доставка: %s\n", esc(d.AddressLine()))
	}
	return fmt.Sprintf(`<b>Новый заказ #%s</b>

%s
%s
%sСтатус: %s

Заказ принят и находится в обработке. Реквизиты для оплаты пришлём в этот чат — обычно это занимает пару минут.`,
		o.Code, t.items(o), sum(o), delivery, status(o.Status))
}

// ClientRequisites is the payment instruction sent together with requisites.
func (t *Texts) ClientRequisites(o contracts.Order) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<b>Оплата заказа #%s</b>\n\n", o.Code)
	fmt.Fprintf(&b, "Сумма к оплате: <b>%s</b>\n\n", Money(o.Total, o.Currency))
	fmt.Fprintf(&b, "<b>Реквизиты:</b>\n<pre>%s</pre>\n\n", esc(o.Requisites))
	if o.PaymentDeadline != nil {
		minutes := int(o.PaymentDeadline.Sub(o.UpdatedAt).Round(time.Minute).Minutes())
		fmt.Fprintf(&b, "На оплату отводится <b>%d мин.</b> — до <b>%s</b>. После этого заказ будет автоматически отменён.\n\n",
			minutes, t.clock(*o.PaymentDeadline))
	}
	b.WriteString("После оплаты отправьте сюда <b>чек в формате PDF</b> — мы проверим платёж и подтвердим заказ.\n\n")
	fmt.Fprintf(&b, "Статус: %s", status(o.Status))
	return b.String()
}

func (t *Texts) ClientReceiptReceived(o contracts.Order) string {
	return fmt.Sprintf(`<b>Чек получен</b>

Заказ #%s
Статус: %s

Проверяем поступление средств — обычно это занимает несколько минут. Результат пришлём сюда.`, o.Code, status(o.Status))
}

func (t *Texts) ClientPaid(o contracts.Order) string {
	return fmt.Sprintf(`<b>Оплата подтверждена</b>

Заказ #%s принят в работу.
Статус: %s

Спасибо за покупку. Если появятся вопросы — пишите прямо сюда.`, o.Code, status(o.Status))
}

func (t *Texts) ClientRejected(o contracts.Order, reason string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<b>Не удалось подтвердить оплату</b>\n\nЗаказ #%s\n", o.Code)
	if reason != "" {
		fmt.Fprintf(&b, "Причина: %s\n", esc(reason))
	}
	b.WriteString("\nПроверьте платёж и отправьте корректный <b>чек в формате PDF</b>")
	if o.PaymentDeadline != nil {
		fmt.Fprintf(&b, " до <b>%s</b>", t.clock(*o.PaymentDeadline))
	}
	fmt.Fprintf(&b, ".\n\nСтатус: %s", status(o.Status))
	return b.String()
}

func (t *Texts) ClientCancelled(o contracts.Order, actor contracts.Actor, reason string) string {
	if actor == contracts.ActorClient {
		return fmt.Sprintf("<b>Заказ #%s отменён</b>\n\nВы отменили заказ. Будем рады видеть вас снова.", o.Code)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<b>Заказ #%s отменён</b>\n", o.Code)
	if reason != "" {
		fmt.Fprintf(&b, "\nПричина: %s\n", esc(reason))
	}
	b.WriteString("\nЕсли это ошибка — просто напишите нам в этот чат.")
	return b.String()
}

func (t *Texts) ClientExpired(o contracts.Order) string {
	return fmt.Sprintf(`<b>Время на оплату истекло</b>

Заказ #%s автоматически отменён. Вы можете оформить новый заказ в каталоге.`, o.Code)
}

func (t *Texts) ClientCompleted(o contracts.Order) string {
	return fmt.Sprintf("<b>Заказ #%s выполнен</b>\n\nСпасибо, что выбрали %s. Будем рады видеть вас снова.", o.Code, esc(t.shopName))
}

func (t *Texts) ClientNeedPDF() string {
	return `<b>Нужен чек в формате PDF</b>

Скриншоты, фото и другие форматы не принимаются.
Скачайте чек в приложении банка («Поделиться» → «PDF») и отправьте его сюда <b>файлом</b>.`
}

func (t *Texts) ClientFileTooBig() string {
	return "Файл слишком большой. Отправьте PDF-чек размером до 20 МБ."
}

func (t *Texts) ClientNoPaymentExpected() string {
	return "У вас нет заказов, ожидающих оплаты. Файл передан менеджеру — он ответит здесь."
}

func (t *Texts) ClientReceiptAlreadyInReview(o contracts.Order) string {
	return fmt.Sprintf("Чек по заказу #%s уже на проверке. Мы напишем, как только подтвердим оплату.", o.Code)
}

func (t *Texts) ClientReceiptTooLate(o contracts.Order) string {
	return fmt.Sprintf("Время на оплату заказа #%s истекло. Напишите менеджеру в этот чат, если вы уже оплатили.", o.Code)
}

func (t *Texts) SharedProduct() string {
	return fmt.Sprintf("С вами поделились товаром из магазина <b>%s</b>. Нажмите кнопку, чтобы посмотреть его.", esc(t.shopName))
}

func (t *Texts) ClientNoManager() string {
	return "Сейчас менеджер не на связи. Оформить заказ можно в каталоге — реквизиты для оплаты придут сюда."
}

func (t *Texts) AdminConnectHint() string {
	return `<b>Чат для заказов не подключён</b>

Сообщения покупателей и новые заказы пока некуда пересылать. Откройте магазин → «Управление» → «Чат для заказов» и подключите группу или личные сообщения.`
}

func (t *Texts) ClientTryLater() string {
	return "Не получилось обработать сообщение. Попробуйте ещё раз через минуту."
}

func (t *Texts) ClientOrders(orders []contracts.Order) string {
	if len(orders) == 0 {
		return "У вас пока нет заказов. Откройте каталог, чтобы выбрать товары."
	}
	var b strings.Builder
	b.WriteString("<b>Ваши заказы</b>\n")
	for i, o := range orders {
		if i == 10 {
			break
		}
		fmt.Fprintf(&b, "\n<b>#%s</b> · %s · %s\n%s", o.Code, Money(o.Total, o.Currency), t.date(o.CreatedAt), status(o.Status))
		b.WriteString("\n")
	}
	return b.String()
}

// ----------------------------------------------------------------- admin ---

// AdminCard is the order card shown in the admin chat.
func (t *Texts) AdminCard(o contracts.Order) string {
	var b strings.Builder
	if o.Status == contracts.StatusAwaitingRequisites {
		fmt.Fprintf(&b, "<b>Новый заказ #%s</b>\n", o.Code)
	} else {
		fmt.Fprintf(&b, "<b>Заказ #%s</b>\n", o.Code)
	}
	fmt.Fprintf(&b, "Покупатель: %s (ID: <code>%d</code>)\n", CustomerLink(o.Customer), o.Customer.ID)
	if name := FullName(o.Customer); name != "" && o.Customer.Username != "" {
		fmt.Fprintf(&b, "Имя: %s\n", esc(name))
	}
	b.WriteString(t.items(o))
	fmt.Fprintf(&b, "\n%s\n", sum(o))
	b.WriteString(deliveryBlock(o.Delivery))
	fmt.Fprintf(&b, "Статус: <b>%s</b>", o.Status.Label())

	if o.Comment != "" {
		fmt.Fprintf(&b, "\nКомментарий: <i>%s</i>", esc(o.Comment))
	}
	if o.Status == contracts.StatusAwaitingPayment && o.PaymentDeadline != nil {
		fmt.Fprintf(&b, "\nОплатить до: <b>%s</b>", t.clock(*o.PaymentDeadline))
	}
	if o.Status == contracts.StatusPaymentReview && o.Receipt != nil {
		b.WriteString("\n\n<b>Покупатель прислал чек</b> — проверьте поступление и подтвердите оплату.")
	}
	if (o.Status == contracts.StatusCancelled || o.Status == contracts.StatusExpired) && o.CancelReason != "" {
		fmt.Fprintf(&b, "\nПричина: %s", esc(o.CancelReason))
	}
	fmt.Fprintf(&b, "\n<i>Создан %s</i>", t.dateTime(o.CreatedAt))
	return b.String()
}

// deliveryBlock lists the recipient and the address; the phone is in <code>
// so a tap copies it.
func deliveryBlock(d *contracts.Delivery) string {
	if d == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n<b>Доставка</b>\nПолучатель: %s\nТелефон: <code>%s</code>\nАдрес: %s\n",
		esc(d.FullName), esc(contracts.PhoneLabel(d.Phone)), esc(d.AddressLine()))
	if d.Comment != "" {
		fmt.Fprintf(&b, "Курьеру: <i>%s</i>\n", esc(d.Comment))
	}
	b.WriteString("\n")
	return b.String()
}

// AdminCaption is the card used as a document caption (Telegram limits
// captions to 1024 characters, so long carts are collapsed).
func (t *Texts) AdminCaption(o contracts.Order) string {
	if card := t.AdminCard(o); len([]rune(card)) <= 1000 {
		return card
	}
	short := o
	short.Items = []contracts.OrderItem{{Name: fmt.Sprintf("%d позиций", len(o.Items)), Quantity: o.ItemsCount()}}
	short.Comment = ""
	return t.AdminCard(short)
}

func (t *Texts) AdminPromptRequisites(o contracts.Order, hasDefault bool, minutes int) string {
	s := fmt.Sprintf(`<b>Реквизиты для заказа #%s</b> · %s
Время на оплату: <b>%d минут</b> — можно переключить кнопками ниже.

Отправьте следующим сообщением текст реквизитов — он уйдёт покупателю вместе с инструкцией по оплате и таймером.
Можно написать здесь или в личные сообщения боту.`, o.Code, Money(o.Total, o.Currency), minutes)
	if hasDefault {
		s += "\n\nИли нажмите «Отправить реквизиты по умолчанию»."
	}
	return s
}

func (t *Texts) AdminPromptReject(o contracts.Order) string {
	return fmt.Sprintf(`<b>Чек по заказу #%s не подходит</b>

Напишите причину следующим сообщением — её увидит покупатель (например: «сумма не совпадает»).
Или нажмите «Без причины».`, o.Code)
}

func (t *Texts) AdminRequisitesSent(o contracts.Order) string {
	s := fmt.Sprintf("Реквизиты по заказу #%s отправлены покупателю.", o.Code)
	if o.PaymentDeadline != nil {
		s += fmt.Sprintf(" Ждём оплату до <b>%s</b>.", t.clock(*o.PaymentDeadline))
	}
	return s
}

func (t *Texts) AdminRejectSent(o contracts.Order) string {
	return fmt.Sprintf("Покупатель получил просьбу прислать новый чек по заказу #%s.", o.Code)
}

func (t *Texts) AdminPromptCancelled() string {
	return "Ввод отменён."
}

func (t *Texts) AdminNoteCancelledByClient(o contracts.Order) string {
	return fmt.Sprintf("<b>Покупатель отменил заказ #%s.</b>", o.Code)
}

func (t *Texts) AdminNoteExpired(o contracts.Order) string {
	return fmt.Sprintf("<b>Заказ #%s:</b> время на оплату истекло, заказ отменён автоматически.", o.Code)
}

func (t *Texts) AdminDeliveryFailed() string {
	return "<b>Сообщение не доставлено:</b> покупатель заблокировал бота или ещё не запускал его."
}

func (t *Texts) AdminGranted(userID int64) string {
	return fmt.Sprintf(`<b>Вы администратор магазина</b>

Ваш ID: <code>%d</code>
Откройте магазин — появится вкладка «Управление»: заказы, каталог, цены, статистика и подключение чата для заказов.`, userID)
}

func (t *Texts) AdminChatConnected(forum bool) string {
	s := "<b>Чат подключён</b>\n\nСюда будут приходить новые заказы с кнопками управления."
	if forum {
		s += "\nУ каждого покупателя будет своя тема: пишите в неё — сообщение уйдёт покупателю."
	} else {
		s += "\nЧтобы ответить покупателю, ответьте (reply) на его сообщение или карточку заказа.\nСовет: включите в группе «Темы» — тогда у каждого покупателя будет своя тема."
	}
	s += "\nОтвечать покупателям может любой участник этого чата."
	return s
}

func (t *Texts) AdminNeedText() string {
	return "Пришлите, пожалуйста, текстом. Чтобы отменить ввод — /cancel"
}

func (t *Texts) AdminHelp(forum bool) string {
	var b strings.Builder
	b.WriteString("<b>Админ-чат магазина</b>\n\n")
	b.WriteString("• Новые заказы приходят карточкой с кнопками «Отправить реквизиты» и «Отменить заказ».\n")
	b.WriteString("• После нажатия «Отправить реквизиты» напишите реквизиты следующим сообщением (здесь или в личке бота).\n")
	b.WriteString("• Когда покупатель пришлёт PDF-чек, появятся кнопки «Подтвердить оплату» и «Чек не подходит».\n")
	if forum {
		b.WriteString("• У каждого покупателя свой топик: всё, что вы пишете в топике, бот пересылает покупателю.\n")
	} else {
		b.WriteString("• Чтобы ответить покупателю, ответьте (reply) на его сообщение или на карточку заказа.\n")
	}
	b.WriteString("• Отвечать покупателям может любой участник этого чата, не только админы магазина.\n")
	b.WriteString("• Сообщения, начинающиеся с <code>//</code>, покупателю не отправляются — это заметки.\n")
	b.WriteString("\nКоманды: /order <code>КОД</code> — показать карточку заказа, /cancel — отменить ввод.")
	return b.String()
}

// TopicName is the forum topic title for a customer.
func TopicName(c contracts.Customer) string {
	name := FullName(c)
	if name == "" {
		name = "Покупатель"
	}
	if c.Username != "" {
		name += " · @" + c.Username
	} else {
		name += " · " + strconv.FormatInt(c.ID, 10)
	}
	if r := []rune(name); len(r) > 120 {
		name = string(r[:120])
	}
	return name
}

// --------------------------------------------------------------- helpers ---

func (t *Texts) items(o contracts.Order) string {
	if len(o.Items) == 1 {
		it := o.Items[0]
		return fmt.Sprintf("Товар: %s (%d шт.)", esc(it.Name), it.Quantity)
	}
	var b strings.Builder
	b.WriteString("Товары:")
	for i, it := range o.Items {
		if i == 15 {
			fmt.Fprintf(&b, "\n… и ещё %d", len(o.Items)-i)
			break
		}
		fmt.Fprintf(&b, "\n• %s (%d шт.)", esc(it.Name), it.Quantity)
	}
	return b.String()
}

func (t *Texts) clock(ts time.Time) string {
	s := ts.In(t.loc).Format("15:04")
	if t.tzLabel != "" {
		s += " " + t.tzLabel
	}
	return s
}

func (t *Texts) date(ts time.Time) string {
	return ts.In(t.loc).Format("02.01.2006")
}

func (t *Texts) dateTime(ts time.Time) string {
	return ts.In(t.loc).Format("02.01 в 15:04")
}

// sum renders the order total, with the promo discount when there is one.
func sum(o contracts.Order) string {
	if o.Discount <= 0 {
		return fmt.Sprintf("Сумма: <b>%s</b>", Money(o.Total, o.Currency))
	}
	return fmt.Sprintf("Сумма: <s>%s</s> <b>%s</b>\nПромокод: <code>%s</code> (−%s)",
		Money(o.Subtotal, o.Currency), Money(o.Total, o.Currency), esc(o.PromoCode), Money(o.Discount, o.Currency))
}

func status(s contracts.OrderStatus) string {
	return s.Label()
}

func esc(s string) string { return html.EscapeString(s) }

// FullName joins first and last name.
func FullName(c contracts.Customer) string {
	return strings.TrimSpace(c.FirstName + " " + c.LastName)
}

// CustomerLink renders @username or a mention link by id.
func CustomerLink(c contracts.Customer) string {
	if c.Username != "" {
		return "@" + esc(c.Username)
	}
	name := FullName(c)
	if name == "" {
		name = "покупатель"
	}
	return fmt.Sprintf(`<a href="tg://user?id=%d">%s</a>`, c.ID, esc(name))
}

// Money formats minor units: 1299000 RUB → "12 990 ₽".
func Money(minor int64, currency string) string {
	neg := minor < 0
	if neg {
		minor = -minor
	}
	units, cents := minor/100, minor%100

	digits := strconv.FormatInt(units, 10)
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteString(" ")
		}
		b.WriteRune(r)
	}
	s := b.String()
	if cents != 0 {
		s += fmt.Sprintf(",%02d", cents)
	}
	if neg {
		s = "−" + s
	}
	symbol := currency
	if currency == "" || currency == "RUB" {
		symbol = "₽"
	}
	return s + " " + symbol
}
