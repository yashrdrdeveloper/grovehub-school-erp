package bootstrapadmin

import (
	"context"
	"errors"
	"testing"

	coresearch "grovehub/libs/core/search"
	foundationperson "grovehub/services/foundation/client/person"
)

type personClient struct {
	resolved   foundationperson.Person
	resolve    foundationperson.ResolvePersonRequest
	got        foundationperson.Person
	get        foundationperson.GetPersonByGIDRequest
	resolveErr error
	getErr     error
}

func (c *personClient) CreatePerson(context.Context, foundationperson.CreatePersonRequest) (foundationperson.Person, bool, error) {
	return foundationperson.Person{}, false, errors.New("unexpected CreatePerson")
}
func (c *personClient) ResolvePerson(_ context.Context, request foundationperson.ResolvePersonRequest) (foundationperson.Person, error) {
	c.resolve = request
	return c.resolved, c.resolveErr
}
func (c *personClient) GetPersonByGID(_ context.Context, request foundationperson.GetPersonByGIDRequest) (foundationperson.Person, error) {
	c.get = request
	return c.got, c.getErr
}
func (c *personClient) UpdatePerson(context.Context, foundationperson.UpdatePersonRequest) (foundationperson.Person, error) {
	return foundationperson.Person{}, errors.New("unexpected UpdatePerson")
}
func (c *personClient) SearchPersons(context.Context, foundationperson.SearchPersonsRequest) (coresearch.Result[foundationperson.Person], error) {
	return coresearch.Result[foundationperson.Person]{}, errors.New("unexpected SearchPersons")
}
func (c *personClient) DeactivatePerson(context.Context, foundationperson.DeactivatePersonRequest) (foundationperson.Person, error) {
	return foundationperson.Person{}, errors.New("unexpected DeactivatePerson")
}

func TestResolveFoundationPersonUsesOwnerResolutionAndChecksContact(t *testing.T) {
	client := &personClient{resolved: activePerson("person-a", "admin@example.test")}
	got, err := resolveFoundationPerson(context.Background(), client, "admin@example.test", "Ada", "Lovelace", "")
	if err != nil || got != "person-a" {
		t.Fatalf("person=%q err=%v", got, err)
	}
	if client.resolve.RequestBody.Email != "admin@example.test" || client.resolve.RequestBody.Names.FirstName != "Ada" || client.resolve.RequestBody.Names.LastName != "Lovelace" {
		t.Fatalf("Foundation received unexpected resolution request: %#v", client.resolve.RequestBody)
	}
}

func TestResolveFoundationPersonValidatesExistingPerson(t *testing.T) {
	client := &personClient{got: activePerson("person-b", "admin@example.test")}
	got, err := resolveFoundationPerson(context.Background(), client, "admin@example.test", "", "", "person-b")
	if err != nil || got != "person-b" || client.get.Params.GID != "person-b" {
		t.Fatalf("person=%q request=%#v err=%v", got, client.get, err)
	}
	client.got.Status = "DEACTIVATED"
	if _, err := resolveFoundationPerson(context.Background(), client, "admin@example.test", "", "", "person-b"); err == nil {
		t.Fatal("inactive Foundation Person was accepted")
	}
	client.got = activePerson("person-b", "other@example.test")
	if _, err := resolveFoundationPerson(context.Background(), client, "admin@example.test", "", "", "person-b"); err == nil {
		t.Fatal("Person without the requested email was accepted")
	}
}

func activePerson(gid, email string) foundationperson.Person {
	return foundationperson.Person{
		GID: gid, Status: "ACTIVE",
		Contacts: foundationperson.ResponseContacts{Emails: []foundationperson.ResponseContactValue{{Value: email, IsPrimary: true}}},
	}
}
