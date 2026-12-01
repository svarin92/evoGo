// Copyright 2026 Stéphane Varin. All rights reserved.
// Use of this source code is governed by the MIT license.
// See the LICENSE file for details.
package controller

type MorphologicalPatterns struct{}

var _ IMorphologicalPatterns = (*MorphologicalPatterns)(nil)

func (mp *MorphologicalPatterns) Discover(phenotypes []string, threshold float64) []MorphologicalPattern {
	return nil
}