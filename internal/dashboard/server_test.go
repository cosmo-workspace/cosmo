package dashboard

import (
	"net/http"
	"net/http/httptest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Dashboard server [session cookie]", func() {

	DescribeTable("Secure attribute of the session cookie:",
		func(cookieInsecure bool, expectSecure bool) {
			s := &Server{
				MaxAgeSeconds:     60,
				CookieDomain:      "test.domain",
				CookieHashKey:     "----+----1----+----2----+----3----+----4----+----5----+----6----",
				CookieBlockKey:    "----+----1----+----2----+----3--",
				CookieSessionName: "test-server",
				CookieInsecure:    cookieInsecure,
			}
			s.setupSessionStore()

			By("login: the cookie of a new session")
			req := httptest.NewRequest(http.MethodPost, "http://localhost/", nil)
			w := httptest.NewRecorder()
			sesInfo, _ := s.SessionInfo("normal-user")
			Expect(s.CreateSession(w, req, sesInfo)).To(Succeed())
			cookies := w.Result().Cookies()
			Expect(cookies).To(HaveLen(1))
			Expect(cookies[0].Name).To(Equal("test-server"))
			Expect(cookies[0].Secure).To(Equal(expectSecure))

			By("logout: the cookie to clear the session")
			w = httptest.NewRecorder()
			s.ClearSession(w)
			cookies = w.Result().Cookies()
			Expect(cookies).To(HaveLen(1))
			Expect(cookies[0].Name).To(Equal("test-server"))
			Expect(cookies[0].MaxAge).To(Equal(-1))
			Expect(cookies[0].Secure).To(Equal(expectSecure))
		},
		Entry("secure by default", false, true),
		Entry("insecure with --cookie-insecure", true, false),
	)
})
