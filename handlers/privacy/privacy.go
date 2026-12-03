// Package privacy serves /privacy. The main site's policy sections describe
// its analytics, ads and visit records, none of which this port has, so the
// sections here are the port's own; only the heading comes from the export.
package privacy

import (
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Updated is the date this port's policy last changed.
const Updated = "2026-12-03"

type section struct {
	Heading    string   `json:"h"`
	Paragraphs []string `json:"p"`
}

type policy struct {
	Updated  string
	Sections []section
}

var policies = map[string]policy{
	"en": {"Last updated: {date}", []section{
		{"Who is responsible", []string{"This port of the site is maintained by Jefferson Gonçalves, in Assis, SP, Brazil, who controls the data described here. Privacy questions: {email}."}},
		{"Cookies", []string{"Only two strictly necessary cookies: the session and the form protection token (XSRF). Both are encrypted and expire after two hours. There are no analytics, advertising or tracking cookies."}},
		{"What is recorded", []string{"No account is needed and no visit records are kept. The server only writes application error logs, which are used to fix bugs."}},
		{"Third parties", []string{"Cloudflare (network delivery and protection), Kronn (the host running the application), the main site jeffersongoncalves.dev.br (whose export API supplies the content) and GitHub (READMEs fetched by the server). No data is sold.", "Images inside a README load from where they point, usually GitHub: your browser fetches them, not the server."}},
		{"Your rights", []string{"Under Brazil's LGPD and the EU GDPR you can ask for access to, correction of or deletion of data about you. Write to {email} and you will get an answer within 15 days."}},
		{"Changes", []string{"This policy is updated when the port changes; the date at the top shows the latest revision."}},
	}},
	"pt": {"Última atualização: {date}", []section{
		{"Quem é o responsável", []string{"Este port do site é mantido por Jefferson Gonçalves, em Assis, SP, Brasil, controlador dos dados descritos aqui. Dúvidas sobre privacidade: {email}."}},
		{"Cookies", []string{"Apenas dois cookies estritamente necessários: a sessão e o token de proteção de formulários (XSRF). Os dois são criptografados e expiram em duas horas. Não há cookies de analytics, publicidade ou rastreamento."}},
		{"O que é registrado", []string{"Não é preciso conta e nenhum registro de visitas é mantido. O servidor só grava logs de erro da aplicação, usados para corrigir bugs."}},
		{"Terceiros", []string{"Cloudflare (entrega e proteção da rede), Kronn (a hospedagem que roda a aplicação), o site principal jeffersongoncalves.dev.br (cuja API de export fornece o conteúdo) e GitHub (READMEs buscados pelo servidor). Nenhum dado é vendido.", "Imagens dentro de um README carregam de onde apontam, geralmente o GitHub: quem as busca é o seu navegador, não o servidor."}},
		{"Seus direitos", []string{"Pela LGPD e pelo GDPR você pode pedir acesso, correção ou exclusão dos seus dados. Escreva para {email} e você terá resposta em até 15 dias."}},
		{"Alterações", []string{"Esta política é atualizada quando o port muda; a data no topo mostra a revisão mais recente."}},
	}},
	"es": {"Última actualización: {date}", []section{
		{"Quién es el responsable", []string{"Este port del sitio lo mantiene Jefferson Gonçalves, en Assis, SP, Brasil, responsable de los datos descritos aquí. Preguntas sobre privacidad: {email}."}},
		{"Cookies", []string{"Solo dos cookies estrictamente necesarias: la sesión y el token de protección de formularios (XSRF). Ambas están cifradas y caducan a las dos horas. No hay cookies de analítica, publicidad ni seguimiento."}},
		{"Qué se registra", []string{"No hace falta cuenta y no se guardan registros de visitas. El servidor solo escribe logs de errores de la aplicación, usados para corregir fallos."}},
		{"Terceros", []string{"Cloudflare (entrega y protección de red), Kronn (el alojamiento que ejecuta la aplicación), el sitio principal jeffersongoncalves.dev.br (cuya API de export proporciona el contenido) y GitHub (READMEs obtenidos por el servidor). No se vende ningún dato.", "Las imágenes dentro de un README se cargan desde donde apuntan, normalmente GitHub: las obtiene tu navegador, no el servidor."}},
		{"Tus derechos", []string{"Según la LGPD de Brasil y el RGPD de la UE puedes pedir acceso, corrección o eliminación de tus datos. Escribe a {email} y recibirás respuesta en un plazo de 15 días."}},
		{"Cambios", []string{"Esta política se actualiza cuando cambia el port; la fecha de arriba indica la última revisión."}},
	}},
	"fr": {"Dernière mise à jour : {date}", []section{
		{"Responsable", []string{"Ce port du site est maintenu par Jefferson Gonçalves, à Assis, SP, Brésil, responsable des données décrites ici. Questions de confidentialité : {email}."}},
		{"Cookies", []string{"Seulement deux cookies strictement nécessaires : la session et le jeton de protection des formulaires (XSRF). Les deux sont chiffrés et expirent après deux heures. Aucun cookie d'analyse, de publicité ou de suivi."}},
		{"Ce qui est enregistré", []string{"Aucun compte n'est nécessaire et aucun journal de visites n'est conservé. Le serveur n'écrit que les journaux d'erreurs de l'application, utilisés pour corriger les bugs."}},
		{"Tiers", []string{"Cloudflare (diffusion et protection réseau), Kronn (l'hébergeur qui exécute l'application), le site principal jeffersongoncalves.dev.br (dont l'API d'export fournit le contenu) et GitHub (README récupérés par le serveur). Aucune donnée n'est vendue.", "Les images d'un README se chargent depuis leur source, généralement GitHub : c'est votre navigateur qui les récupère, pas le serveur."}},
		{"Vos droits", []string{"En vertu de la LGPD brésilienne et du RGPD européen, vous pouvez demander l'accès, la rectification ou la suppression de vos données. Écrivez à {email} et vous recevrez une réponse sous 15 jours."}},
		{"Modifications", []string{"Cette politique est mise à jour lorsque le port change ; la date en haut indique la dernière révision."}},
	}},
	"de": {"Zuletzt aktualisiert: {date}", []section{
		{"Verantwortlicher", []string{"Dieser Port der Website wird von Jefferson Gonçalves in Assis, SP, Brasilien, betrieben, der für die hier beschriebenen Daten verantwortlich ist. Fragen zum Datenschutz: {email}."}},
		{"Cookies", []string{"Nur zwei unbedingt erforderliche Cookies: die Sitzung und das Formularschutz-Token (XSRF). Beide sind verschlüsselt und laufen nach zwei Stunden ab. Es gibt keine Analyse-, Werbe- oder Tracking-Cookies."}},
		{"Was gespeichert wird", []string{"Ein Konto ist nicht nötig und es werden keine Besuchsprotokolle geführt. Der Server schreibt nur Fehlerprotokolle der Anwendung, um Fehler zu beheben."}},
		{"Dritte", []string{"Cloudflare (Auslieferung und Schutz), Kronn (der Host, der die Anwendung betreibt), die Hauptseite jeffersongoncalves.dev.br (deren Export-API die Inhalte liefert) und GitHub (READMEs, vom Server abgerufen). Es werden keine Daten verkauft.", "Bilder in einem README werden von ihrer Quelle geladen, meist GitHub: Ihr Browser ruft sie ab, nicht der Server."}},
		{"Ihre Rechte", []string{"Nach der brasilianischen LGPD und der EU-DSGVO können Sie Auskunft, Berichtigung oder Löschung Ihrer Daten verlangen. Schreiben Sie an {email}; Sie erhalten innerhalb von 15 Tagen eine Antwort."}},
		{"Änderungen", []string{"Diese Richtlinie wird aktualisiert, wenn sich der Port ändert; das Datum oben zeigt die letzte Überarbeitung."}},
	}},
}

func Index(r *web.Request) *web.Response {
	site, err := actions.Site(r)
	if err != nil {
		return web.Fail(err)
	}

	locale := r.PathValue("locale")
	text := site.CopyFor(locale, "privacy")["privacy"]
	head.Merge(r, head.Head{Title: actions.Text(text, "title"), Description: actions.Text(text, "sub")})

	p, ok := policies[strings.ToLower(models.Locale(locale)[:2])]
	if !ok {
		p = policies["en"]
	}
	fill := strings.NewReplacer("{email}", site.Social["email"], "{date}", Updated)
	sections := make([]section, len(p.Sections))
	for i, s := range p.Sections {
		sections[i] = section{s.Heading, make([]string, len(s.Paragraphs))}
		for j, paragraph := range s.Paragraphs {
			sections[i].Paragraphs[j] = fill.Replace(paragraph)
		}
	}

	return inertia.Render("Privacy", inertia.Props{
		"copy":     map[string]any{"title": text["title"], "sub": text["sub"]},
		"updated":  fill.Replace(p.Updated),
		"sections": sections,
	})
}
