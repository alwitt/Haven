// Package store - data storage controllers
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/alwitt/goutils"
	"github.com/alwitt/haven/db"
	"github.com/alwitt/haven/encryption"
	"github.com/alwitt/haven/models"
	"github.com/apex/log"
)

/*
ProtectedKVStore protected key store record KVs after encrypting value

A call that acts on one key finds it by name. Each such call has a ...ByID twin, which finds
the key by its record ID instead. A record ID stays the same when the key is renamed, and a
name does not, so an application that keeps the ID can still find the key after a rename.
*/
type ProtectedKVStore interface {
	/*
		RecordKeyValue record a key value pair

		maxVersions sets the most versions the key keeps. nil leaves the key's limit as it is,
		so a new key keeps every version. A new key is created with the given limit. An
		existing key whose limit differs has it changed, and enforced, before the value is
		written. Removing a limit takes UpdateMaxKeyVersions.

			@param ctx context.Context - execution context
			@param key string - key
			@param value []byte - value
			@param timestamp time.Time - record timestamp
			@param maxVersions *int - the most versions the key keeps; nil leaves the limit as
			    it is. When set, it must be at least 1.
			@param activeDBClient Database - existing database transaction
			@returns the record and record version entry
	*/
	RecordKeyValue(
		ctx context.Context,
		key string,
		value []byte,
		timestamp time.Time,
		maxVersions *int,
		activeDBClient db.Database,
	) (models.Record, models.RecordVersion, error)

	/*
		RecordKeyValueByID record a value for a key found by its record ID

		It works as RecordKeyValue does, except that it never creates a key. A new key has no
		record ID yet, so a record ID that matches no key fails with a goutils.NotFoundError.

			@param ctx context.Context - execution context
			@param recordID string - the key's record ID
			@param value []byte - value
			@param timestamp time.Time - record timestamp
			@param maxVersions *int - the most versions the key keeps; nil leaves the limit as
			    it is. When set, it must be at least 1.
			@param activeDBClient Database - existing database transaction
			@returns the record and record version entry
	*/
	RecordKeyValueByID(
		ctx context.Context,
		recordID string,
		value []byte,
		timestamp time.Time,
		maxVersions *int,
		activeDBClient db.Database,
	) (models.Record, models.RecordVersion, error)

	/*
		GetKey find a key by name

			@param ctx context.Context - execution context
			@param key string - key
			@param activeDBClient Database - existing database transaction
			@returns the key's record
	*/
	GetKey(ctx context.Context, key string, activeDBClient db.Database) (models.Record, error)

	/*
		GetKeyByID find a key by its record ID

			@param ctx context.Context - execution context
			@param recordID string - the key's record ID
			@param activeDBClient Database - existing database transaction
			@returns the key's record
	*/
	GetKeyByID(
		ctx context.Context, recordID string, activeDBClient db.Database,
	) (models.Record, error)

	/*
		ListKeyVersions list the versions of a key

			@param ctx context.Context - execution context
			@param key string - key
			@param activeDBClient Database - existing database transaction
			@returns the record and its associated versions
	*/
	ListKeyVersions(
		ctx context.Context, key string, activeDBClient db.Database,
	) (models.Record, []models.RecordVersion, error)

	/*
		ListKeyVersionsByID list the versions of a key found by its record ID

			@param ctx context.Context - execution context
			@param recordID string - the key's record ID
			@param activeDBClient Database - existing database transaction
			@returns the record and its associated versions
	*/
	ListKeyVersionsByID(
		ctx context.Context, recordID string, activeDBClient db.Database,
	) (models.Record, []models.RecordVersion, error)

	/*
		GetValueOfKeyAtVersionID get the value of a key at a particular version by ID

			@param ctx context.Context - execution context
			@param versionID string - the version ID
			@param activeDBClient Database - existing database transaction
			@return decrypted value of that version
	*/
	GetValueOfKeyAtVersionID(
		ctx context.Context, versionID string, activeDBClient db.Database,
	) ([]byte, error)

	/*
		GetValueOfKeyAtVersion get the value of a key at particular version

			@param ctx context.Context - execution context
			@param versionEntry models.RecordVersion - the version
			@param activeDBClient Database - existing database transaction
			@return decrypted value of that version
	*/
	GetValueOfKeyAtVersion(
		ctx context.Context, versionEntry models.RecordVersion, activeDBClient db.Database,
	) ([]byte, error)

	/*
		DeleteKey delete a key from storage

			@param ctx context.Context - execution context
			@param key string - key
			@param activeDBClient Database - existing database transaction
	*/
	DeleteKey(ctx context.Context, key string, activeDBClient db.Database) error

	/*
		DeleteKeyByID delete a key, found by its record ID, from storage

			@param ctx context.Context - execution context
			@param recordID string - the key's record ID
			@param activeDBClient Database - existing database transaction
	*/
	DeleteKeyByID(ctx context.Context, recordID string, activeDBClient db.Database) error

	/*
		UpdateMaxKeyVersions change the most versions a key keeps

		The new limit is enforced at once: if the key holds more versions than it allows, the
		oldest are pruned.

			@param ctx context.Context - execution context
			@param key string - key
			@param maxVersions *int - the most versions the key keeps; nil removes the limit.
			    When set, it must be at least 1.
			@param activeDBClient Database - existing database transaction
			@returns the updated record
	*/
	UpdateMaxKeyVersions(
		ctx context.Context, key string, maxVersions *int, activeDBClient db.Database,
	) (models.Record, error)

	/*
		UpdateMaxKeyVersionsByID change the most versions a key, found by its record ID, keeps

		The new limit is enforced at once: if the key holds more versions than it allows, the
		oldest are pruned.

			@param ctx context.Context - execution context
			@param recordID string - the key's record ID
			@param maxVersions *int - the most versions the key keeps; nil removes the limit.
			    When set, it must be at least 1.
			@param activeDBClient Database - existing database transaction
			@returns the updated record
	*/
	UpdateMaxKeyVersionsByID(
		ctx context.Context, recordID string, maxVersions *int, activeDBClient db.Database,
	) (models.Record, error)

	/*
		RenameKey give a key a new name

		The key keeps its record ID, its version limit and every version, and each version
		still decrypts. Renaming a key to the name it already has changes nothing. A name
		already in use by another key fails with a goutils.ConsistencyError.

			@param ctx context.Context - execution context
			@param key string - key
			@param newKey string - the key's new name
			@param activeDBClient Database - existing database transaction
			@returns the updated record
	*/
	RenameKey(
		ctx context.Context, key string, newKey string, activeDBClient db.Database,
	) (models.Record, error)

	/*
		RenameKeyByID give a key, found by its record ID, a new name

		The key keeps its record ID, its version limit and every version, and each version
		still decrypts. Renaming a key to the name it already has changes nothing. A name
		already in use by another key fails with a goutils.ConsistencyError.

			@param ctx context.Context - execution context
			@param recordID string - the key's record ID
			@param newKey string - the key's new name
			@param activeDBClient Database - existing database transaction
			@returns the updated record
	*/
	RenameKeyByID(
		ctx context.Context, recordID string, newKey string, activeDBClient db.Database,
	) (models.Record, error)
}

// keyLookup how a store call finds the key it acts on: by name, or by record ID
//
// Each call and its ...ByID twin share one body, which takes a keyLookup, so the two cannot
// drift apart.
type keyLookup struct {
	// value the key name, or the key's record ID when byID is set
	value string
	// byID whether value is a record ID
	byID bool
}

// byName find a key by its name
func byName(key string) keyLookup {
	return keyLookup{value: key}
}

// byRecordID find a key by its record ID
func byRecordID(recordID string) keyLookup {
	return keyLookup{value: recordID, byID: true}
}

// String name the key in messages, the way the caller named it
func (k keyLookup) String() string {
	if k.byID {
		return fmt.Sprintf("key with record ID %s", k.value)
	}
	return fmt.Sprintf("key '%s'", k.value)
}

// find read the key's record in the given transaction
func (k keyLookup) find(ctx context.Context, dbClient db.Database) (models.Record, error) {
	if k.byID {
		return dbClient.GetRecord(ctx, k.value)
	}
	return dbClient.GetRecordByName(ctx, k.value)
}

// protectedKVStore implements ProtectedKVStore
type protectedKVStore struct {
	goutils.Component

	persistence db.Client

	cryptoEngine encryption.CryptographyEngine

	workingKey models.EncryptionKey
}

/*
NewProtectedKVStore define new protected KV store

The store does not create encryption keys, and refuses to open against a system which is
not ready for normal operation. Both belong to maintenance actions, and failing here rather
than at the first write is what gives the embedding application somewhere sensible to report
the problem.

	@param ctx context.Context - execution context
	@param persistence db.Client - persistence layer client
	@param cryptoEngine encryption.CryptographyEngine - cryptography engine
	@returns store instance
*/
func NewProtectedKVStore(
	ctx context.Context, persistence db.Client, cryptoEngine encryption.CryptographyEngine,
) (ProtectedKVStore, error) {
	logTags := log.Fields{"package": "haven", "module": "store", "component": "protected-kv-store"}

	instance := &protectedKVStore{
		Component: goutils.Component{
			LogTags: logTags,
			LogTagModifiers: []goutils.LogMetadataModifier{
				goutils.ModifyLogMetadataByRestRequestParam,
			},
		},
		persistence:  persistence,
		cryptoEngine: cryptoEngine,
	}

	// Verify the system is open for business, and prepare the working encryption key. Both
	// read in one transaction, so the key is the one that state refers to.
	if dbErr := persistence.UseDatabaseInTransaction(
		ctx, func(dbCtx context.Context, dbClient db.Database) error {
			params, err := dbClient.GetSystemParamEntry(dbCtx)
			if err != nil {
				return goutils.NewPersistenceError(
					"failed to read the system parameter entry", err, true,
				)
			}
			if params.State != models.SystemStateReady {
				return goutils.NewRuntimeError(fmt.Sprintf(
					"system is in state '%s'; complete the outstanding maintenance action before "+
						"opening a KV store", params.State,
				), nil, true)
			}

			activeKeys, err := cryptoEngine.ListEncryptionKeys(
				dbCtx,
				db.EncryptionKeyQueryFilter{
					TargetState: []models.EncryptionKeyStateENUMType{models.EncryptionKeyStateActive},
				},
				dbClient,
			)
			if err != nil {
				return goutils.NewPersistenceError("failed to list active encryption keys", err, true)
			}

			if len(activeKeys) == 0 {
				return goutils.NewRuntimeError(
					"system holds no active encryption key; initialize it before opening a KV store",
					nil, true,
				)
			}

			instance.workingKey = activeKeys[0]

			return nil
		},
	); dbErr != nil {
		return nil, models.NewKVStoreError("failed to prepare working encryption key", dbErr, true)
	}

	return instance, nil
}

/*
RecordKeyValue record a key value pair

maxVersions sets the most versions the key keeps. nil leaves the key's limit as it is, so a
new key keeps every version. A new key is created with the given limit. An existing key
whose limit differs has it changed, and enforced, before the value is written. Removing a
limit takes UpdateMaxKeyVersions.

	@param ctx context.Context - execution context
	@param key string - key
	@param value []byte - value
	@param timestamp time.Time - record timestamp
	@param maxVersions *int - the most versions the key keeps; nil leaves the limit as it
	    is. When set, it must be at least 1.
	@param activeDBClient Database - existing database transaction
	@returns the record and record version entry
*/
func (s *protectedKVStore) RecordKeyValue(
	ctx context.Context,
	key string,
	value []byte,
	timestamp time.Time,
	maxVersions *int,
	activeDBClient db.Database,
) (models.Record, models.RecordVersion, error) {
	return s.recordKeyValue(ctx, byName(key), value, timestamp, maxVersions, activeDBClient)
}

/*
RecordKeyValueByID record a value for a key found by its record ID

It works as RecordKeyValue does, except that it never creates a key. A new key has no record
ID yet, so a record ID that matches no key fails with a goutils.NotFoundError.

	@param ctx context.Context - execution context
	@param recordID string - the key's record ID
	@param value []byte - value
	@param timestamp time.Time - record timestamp
	@param maxVersions *int - the most versions the key keeps; nil leaves the limit as it
	    is. When set, it must be at least 1.
	@param activeDBClient Database - existing database transaction
	@returns the record and record version entry
*/
func (s *protectedKVStore) RecordKeyValueByID(
	ctx context.Context,
	recordID string,
	value []byte,
	timestamp time.Time,
	maxVersions *int,
	activeDBClient db.Database,
) (models.Record, models.RecordVersion, error) {
	return s.recordKeyValue(
		ctx, byRecordID(recordID), value, timestamp, maxVersions, activeDBClient,
	)
}

// recordKeyValue record a value for the key a lookup finds
//
// A key found by name is created when it does not exist yet. A key found by record ID is
// not, since a new key has no record ID yet.
func (s *protectedKVStore) recordKeyValue(
	ctx context.Context,
	lookup keyLookup,
	value []byte,
	timestamp time.Time,
	maxVersions *int,
	activeDBClient db.Database,
) (models.Record, models.RecordVersion, error) {
	var recordEntry models.Record
	var versionEntry models.RecordVersion

	// The AEAD cannot seal an empty message, so refuse before touching the database
	if len(value) == 0 {
		return models.Record{}, models.RecordVersion{}, models.NewKVStoreError(
			fmt.Sprintf("value for %s is empty", lookup), nil, true,
		)
	}

	if dbErr := db.ActiveSessionWrapper(
		ctx, activeDBClient, s.persistence, func(dbCtx context.Context, dbClient db.Database) error {
			var err error

			// Prepare data record
			recordEntry, err = lookup.find(dbCtx, dbClient)
			if err != nil {
				var notFound goutils.NotFoundError
				if lookup.byID || !errors.As(err, &notFound) {
					return goutils.NewPersistenceError(
						fmt.Sprintf("failed to fetch %s", lookup), err, true,
					)
				}
				// Make a new record
				recordEntry, err = dbClient.DefineNewRecord(dbCtx, lookup.value, maxVersions)
				if err != nil {
					return goutils.NewPersistenceError("failed to define new data record", err, true)
				}
			} else if maxVersions != nil &&
				!recordEntry.SameVersionLimit(maxVersions) {
				// The new version is written under the limit the caller asked for
				recordEntry, err = dbClient.UpdateRecordVersionLimits(
					dbCtx, recordEntry.ID, maxVersions,
				)
				if err != nil {
					return goutils.NewPersistenceError(
						fmt.Sprintf("failed to change version limit of %s", lookup), err, true,
					)
				}
			}

			// The version ID is bound into the cipher text, so it is fixed before encrypting
			versionID := db.NewRecordVersionID()
			additional := models.RecordVersion{
				ID: versionID, RecordID: recordEntry.ID, EncKeyID: s.workingKey.ID,
			}.AssociatedData()

			// Encrypt the data
			theKey, encrypted, err := s.cryptoEngine.EncryptData(
				dbCtx, s.workingKey.ID, value, additional, dbClient,
			)
			if err != nil {
				return goutils.NewPersistenceError("failed to encrypt record value", err, true)
			}

			// Prepare new version
			versionEntry, err = dbClient.DefineNewVersionForRecord(
				dbCtx, recordEntry, versionID, theKey, encrypted.CipherText, encrypted.Nonce, timestamp,
			)
			if err != nil {
				return goutils.NewPersistenceError("failed to insert new record version", err, true)
			}

			return nil
		},
	); dbErr != nil {
		return models.Record{},
			models.RecordVersion{},
			models.NewKVStoreError(fmt.Sprintf("failed to record %s", lookup), dbErr, true)
	}

	return recordEntry, versionEntry, nil
}

/*
GetKey find a key by name

	@param ctx context.Context - execution context
	@param key string - key
	@param activeDBClient Database - existing database transaction
	@returns the key's record
*/
func (s *protectedKVStore) GetKey(
	ctx context.Context, key string, activeDBClient db.Database,
) (models.Record, error) {
	return s.getKey(ctx, byName(key), activeDBClient)
}

/*
GetKeyByID find a key by its record ID

	@param ctx context.Context - execution context
	@param recordID string - the key's record ID
	@param activeDBClient Database - existing database transaction
	@returns the key's record
*/
func (s *protectedKVStore) GetKeyByID(
	ctx context.Context, recordID string, activeDBClient db.Database,
) (models.Record, error) {
	return s.getKey(ctx, byRecordID(recordID), activeDBClient)
}

// getKey find the record of the key a lookup finds
func (s *protectedKVStore) getKey(
	ctx context.Context, lookup keyLookup, activeDBClient db.Database,
) (models.Record, error) {
	var recordEntry models.Record

	if dbErr := db.ActiveSessionWrapper(
		ctx, activeDBClient, s.persistence, func(dbCtx context.Context, dbClient db.Database) error {
			var err error
			recordEntry, err = lookup.find(dbCtx, dbClient)
			if err != nil {
				return goutils.NewPersistenceError(fmt.Sprintf("failed to find %s", lookup), err, true)
			}
			return nil
		},
	); dbErr != nil {
		return models.Record{}, models.NewKVStoreError(
			fmt.Sprintf("failed to get %s", lookup), dbErr, true,
		)
	}

	return recordEntry, nil
}

/*
ListKeyVersions list the versions of a key

	@param ctx context.Context - execution context
	@param key string - key
	@param activeDBClient Database - existing database transaction
	@returns the record and its associated versions
*/
func (s *protectedKVStore) ListKeyVersions(
	ctx context.Context, key string, activeDBClient db.Database,
) (models.Record, []models.RecordVersion, error) {
	return s.listKeyVersions(ctx, byName(key), activeDBClient)
}

/*
ListKeyVersionsByID list the versions of a key found by its record ID

	@param ctx context.Context - execution context
	@param recordID string - the key's record ID
	@param activeDBClient Database - existing database transaction
	@returns the record and its associated versions
*/
func (s *protectedKVStore) ListKeyVersionsByID(
	ctx context.Context, recordID string, activeDBClient db.Database,
) (models.Record, []models.RecordVersion, error) {
	return s.listKeyVersions(ctx, byRecordID(recordID), activeDBClient)
}

// listKeyVersions list the versions of the key a lookup finds
func (s *protectedKVStore) listKeyVersions(
	ctx context.Context, lookup keyLookup, activeDBClient db.Database,
) (models.Record, []models.RecordVersion, error) {
	var recordEntry models.Record
	var versionEntries []models.RecordVersion

	if dbErr := db.ActiveSessionWrapper(
		ctx, activeDBClient, s.persistence, func(dbCtx context.Context, dbClient db.Database) error {
			var err error

			// Prepare data record
			recordEntry, err = lookup.find(dbCtx, dbClient)
			if err != nil {
				return goutils.NewPersistenceError(fmt.Sprintf("failed to find %s", lookup), err, true)
			}

			versionEntries, err = dbClient.ListVersionsOfOneRecord(
				dbCtx, recordEntry, db.RecordVersionQueryFilter{},
			)
			if err != nil {
				return goutils.NewPersistenceError(
					fmt.Sprintf("failed to list key %s versions", recordEntry.ID), err, true,
				)
			}

			return nil
		},
	); dbErr != nil {
		return models.Record{}, nil, models.NewKVStoreError(
			fmt.Sprintf("failed to list versions of %s", lookup), dbErr, true,
		)
	}

	return recordEntry, versionEntries, nil
}

/*
GetValueOfKeyAtVersionID get the value of a key at a particular version by ID

	@param ctx context.Context - execution context
	@param versionID string - the version ID
	@param activeDBClient Database - existing database transaction
	@return decrypted value of that version
*/
func (s *protectedKVStore) GetValueOfKeyAtVersionID(
	ctx context.Context, versionID string, activeDBClient db.Database,
) ([]byte, error) {
	var versionEntry models.RecordVersion

	if dbErr := db.ActiveSessionWrapper(
		ctx, activeDBClient, s.persistence, func(dbCtx context.Context, dbClient db.Database) error {
			var err error
			versionEntry, err = dbClient.GetRecordVersion(dbCtx, versionID)
			if err != nil {
				return goutils.NewPersistenceError(
					fmt.Sprintf("failed to find key version %s", versionID), err, true,
				)
			}
			return nil
		},
	); dbErr != nil {
		return nil, models.NewKVStoreError(
			fmt.Sprintf("failed to find key version %s", versionID), dbErr, true,
		)
	}

	// Decrypt the value
	_, plainText, err := s.cryptoEngine.DecryptData(
		ctx, versionEntry.EncKeyID, encryption.EncryptedData{
			CipherText: versionEntry.EncValue, Nonce: versionEntry.EncNonce,
		}, versionEntry.AssociatedData(), activeDBClient,
	)
	if err != nil {
		return nil, models.NewKVStoreError(
			fmt.Sprintf("failed to decrypt key version %s", versionID), err, true,
		)
	}

	return plainText, nil
}

/*
GetValueOfKeyAtVersion get the value of a key at particular version

	@param ctx context.Context - execution context
	@param versionEntry models.RecordVersion - the version
	@param activeDBClient Database - existing database transaction
	@return decrypted value of that version
*/
func (s *protectedKVStore) GetValueOfKeyAtVersion(
	ctx context.Context, versionEntry models.RecordVersion, activeDBClient db.Database,
) ([]byte, error) {
	// Decrypt the value
	_, plainText, err := s.cryptoEngine.DecryptData(
		ctx, versionEntry.EncKeyID, encryption.EncryptedData{
			CipherText: versionEntry.EncValue, Nonce: versionEntry.EncNonce,
		}, versionEntry.AssociatedData(), activeDBClient,
	)
	if err != nil {
		return nil, models.NewKVStoreError(
			fmt.Sprintf("failed to decrypt key version %s", versionEntry.ID), err, true,
		)
	}

	return plainText, nil
}

/*
DeleteKey delete a key from storage

	@param ctx context.Context - execution context
	@param key string - key
	@param activeDBClient Database - existing database transaction
*/
func (s *protectedKVStore) DeleteKey(
	ctx context.Context, key string, activeDBClient db.Database,
) error {
	return s.deleteKey(ctx, byName(key), activeDBClient)
}

/*
DeleteKeyByID delete a key, found by its record ID, from storage

	@param ctx context.Context - execution context
	@param recordID string - the key's record ID
	@param activeDBClient Database - existing database transaction
*/
func (s *protectedKVStore) DeleteKeyByID(
	ctx context.Context, recordID string, activeDBClient db.Database,
) error {
	return s.deleteKey(ctx, byRecordID(recordID), activeDBClient)
}

// deleteKey delete the key a lookup finds, and every version of it
func (s *protectedKVStore) deleteKey(
	ctx context.Context, lookup keyLookup, activeDBClient db.Database,
) error {
	if dbErr := db.ActiveSessionWrapper(
		ctx, activeDBClient, s.persistence, func(dbCtx context.Context, dbClient db.Database) error {
			// Prepare data record
			recordEntry, err := lookup.find(dbCtx, dbClient)
			if err != nil {
				return goutils.NewPersistenceError(fmt.Sprintf("failed to find %s", lookup), err, true)
			}

			if err := dbClient.DeleteRecord(dbCtx, recordEntry.ID); err != nil {
				return goutils.NewPersistenceError(
					fmt.Sprintf("failed to delete %s", lookup), err, true,
				)
			}
			return nil
		},
	); dbErr != nil {
		return models.NewKVStoreError(
			fmt.Sprintf("failed to delete %s and its versions", lookup), dbErr, true,
		)
	}

	return nil
}

/*
UpdateMaxKeyVersions change the most versions a key keeps

The new limit is enforced at once: if the key holds more versions than it allows, the oldest
are pruned.

	@param ctx context.Context - execution context
	@param key string - key
	@param maxVersions *int - the most versions the key keeps; nil removes the limit. When
	    set, it must be at least 1.
	@param activeDBClient Database - existing database transaction
	@returns the updated record
*/
func (s *protectedKVStore) UpdateMaxKeyVersions(
	ctx context.Context, key string, maxVersions *int, activeDBClient db.Database,
) (models.Record, error) {
	return s.updateMaxKeyVersions(ctx, byName(key), maxVersions, activeDBClient)
}

/*
UpdateMaxKeyVersionsByID change the most versions a key, found by its record ID, keeps

The new limit is enforced at once: if the key holds more versions than it allows, the oldest
are pruned.

	@param ctx context.Context - execution context
	@param recordID string - the key's record ID
	@param maxVersions *int - the most versions the key keeps; nil removes the limit. When
	    set, it must be at least 1.
	@param activeDBClient Database - existing database transaction
	@returns the updated record
*/
func (s *protectedKVStore) UpdateMaxKeyVersionsByID(
	ctx context.Context, recordID string, maxVersions *int, activeDBClient db.Database,
) (models.Record, error) {
	return s.updateMaxKeyVersions(ctx, byRecordID(recordID), maxVersions, activeDBClient)
}

// updateMaxKeyVersions change the most versions the key a lookup finds keeps
func (s *protectedKVStore) updateMaxKeyVersions(
	ctx context.Context, lookup keyLookup, maxVersions *int, activeDBClient db.Database,
) (models.Record, error) {
	var recordEntry models.Record

	if dbErr := db.ActiveSessionWrapper(
		ctx, activeDBClient, s.persistence, func(dbCtx context.Context, dbClient db.Database) error {
			var err error

			recordEntry, err = lookup.find(dbCtx, dbClient)
			if err != nil {
				return goutils.NewPersistenceError(fmt.Sprintf("failed to find %s", lookup), err, true)
			}

			recordEntry, err = dbClient.UpdateRecordVersionLimits(dbCtx, recordEntry.ID, maxVersions)
			if err != nil {
				return goutils.NewPersistenceError(
					fmt.Sprintf("failed to change version limit of %s", lookup), err, true,
				)
			}
			return nil
		},
	); dbErr != nil {
		return models.Record{}, models.NewKVStoreError(
			fmt.Sprintf("failed to update version limit of %s", lookup), dbErr, true,
		)
	}

	return recordEntry, nil
}

/*
RenameKey give a key a new name

The key keeps its record ID, its version limit and every version, and each version still
decrypts. Renaming a key to the name it already has changes nothing. A name already in use
by another key fails with a goutils.ConsistencyError.

	@param ctx context.Context - execution context
	@param key string - key
	@param newKey string - the key's new name
	@param activeDBClient Database - existing database transaction
	@returns the updated record
*/
func (s *protectedKVStore) RenameKey(
	ctx context.Context, key string, newKey string, activeDBClient db.Database,
) (models.Record, error) {
	return s.renameKey(ctx, byName(key), newKey, activeDBClient)
}

/*
RenameKeyByID give a key, found by its record ID, a new name

The key keeps its record ID, its version limit and every version, and each version still
decrypts. Renaming a key to the name it already has changes nothing. A name already in use
by another key fails with a goutils.ConsistencyError.

	@param ctx context.Context - execution context
	@param recordID string - the key's record ID
	@param newKey string - the key's new name
	@param activeDBClient Database - existing database transaction
	@returns the updated record
*/
func (s *protectedKVStore) RenameKeyByID(
	ctx context.Context, recordID string, newKey string, activeDBClient db.Database,
) (models.Record, error) {
	return s.renameKey(ctx, byRecordID(recordID), newKey, activeDBClient)
}

// renameKey give the key a lookup finds a new name
func (s *protectedKVStore) renameKey(
	ctx context.Context, lookup keyLookup, newKey string, activeDBClient db.Database,
) (models.Record, error) {
	var recordEntry models.Record

	if dbErr := db.ActiveSessionWrapper(
		ctx, activeDBClient, s.persistence, func(dbCtx context.Context, dbClient db.Database) error {
			var err error

			recordEntry, err = lookup.find(dbCtx, dbClient)
			if err != nil {
				return goutils.NewPersistenceError(fmt.Sprintf("failed to find %s", lookup), err, true)
			}

			recordEntry, err = dbClient.UpdateRecordName(dbCtx, recordEntry.ID, newKey)
			if err != nil {
				return goutils.NewPersistenceError(
					fmt.Sprintf("failed to rename %s to '%s'", lookup, newKey), err, true,
				)
			}
			return nil
		},
	); dbErr != nil {
		return models.Record{}, models.NewKVStoreError(
			fmt.Sprintf("failed to rename %s", lookup), dbErr, true,
		)
	}

	return recordEntry, nil
}
