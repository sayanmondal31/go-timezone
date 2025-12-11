package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call24(lat, lng float64) int {
	if lat < 71.384879 {
		if lng < 15.553064 {
			if lat < 54.399122 {
				if lng < 7.549946 {
					return 323
				} else {
					if tzpolygon.Poly[1604].Contains(lat, lng) {
						return 374
					} else {
						return 323
					}
				}
			} else if lat < 55.099161 {
				if lng < 14.078231 {
					if lng < 11.529757 {
						if tzpolygon.Poly[1605].Contains(lat, lng) {
							return 323
						} else {
							return 330
						}
					} else {
						if tzpolygon.Poly[1606].Contains(lat, lng) {
							return 330
						} else {
							return 323
						}
					}
				} else {
					return 330
				}
			} else if lat < 62.278222 {
				if lng < 10.246714 {
					if tzpolygon.Poly[1607].Contains(lat, lng) {
						return 351
					} else {
						return 330
					}
				} else if lat < 58.688691 {
					if tzpolygon.Poly[1608].Contains(lat, lng) {
						return 364
					} else {
						return 330
					}
				} else {
					if tzpolygon.Poly[1609].Contains(lat, lng) {
						return 351
					} else {
						return 364
					}
				}
			} else {
				if tzpolygon.Poly[1610].Contains(lat, lng) {
					return 364
				} else {
					return 351
				}
			}
		} else if lat < 56.450421 {
			if lng < 26.835520 {
				if lng < 16.993665 {
					if lat < 55.307816 {
						return 364
					} else {
						return 374
					}
				} else if lng < 21.914593 {
					if tzpolygon.Poly[1611].Contains(lat, lng) {
						return 355
					}
					if tzpolygon.Poly[1612].Contains(lat, lng) {
						return 372
					}
					if tzpolygon.Poly[1613].Contains(lat, lng) {
						return 374
					} else {
						return 338
					}
				} else if lng < 24.375056 {
					if lat < 55.087877 {
						if lng < 23.144825 {
							if tzpolygon.Poly[1614].Contains(lat, lng) {
								return 338
							}
							if tzpolygon.Poly[1615].Contains(lat, lng) {
								return 374
							} else {
								return 372
							}
						} else {
							if tzpolygon.Poly[1616].Contains(lat, lng) {
								return 348
							}
							if tzpolygon.Poly[1617].Contains(lat, lng) {
								return 374
							} else {
								return 372
							}
						}
					} else {
						if tzpolygon.Poly[1618].Contains(lat, lng) {
							return 372
						} else {
							return 355
						}
					}
				} else if lat < 55.087877 {
					if tzpolygon.Poly[1619].Contains(lat, lng) {
						return 372
					} else {
						return 348
					}
				} else if lng < 25.605288 {
					if tzpolygon.Poly[1620].Contains(lat, lng) {
						return 372
					} else {
						return 355
					}
				} else {
					if tzpolygon.Poly[1621].Contains(lat, lng) {
						return 348
					}
					if tzpolygon.Poly[1622].Contains(lat, lng) {
						return 355
					} else {
						return 372
					}
				}
			} else if lng < 32.363125 {
				if lng < 29.599322 {
					if tzpolygon.Poly[1623].Contains(lat, lng) {
						return 350
					}
					if tzpolygon.Poly[1624].Contains(lat, lng) {
						return 355
					} else {
						return 348
					}
				} else if lng < 30.981224 {
					if tzpolygon.Poly[1625].Contains(lat, lng) {
						return 350
					}
					if tzpolygon.Poly[1626].Contains(lat, lng) {
						return 350
					} else {
						return 348
					}
				} else {
					if tzpolygon.Poly[1627].Contains(lat, lng) {
						return 348
					}
					if tzpolygon.Poly[1628].Contains(lat, lng) {
						return 348
					} else {
						return 350
					}
				}
			} else {
				if tzpolygon.Poly[1629].Contains(lat, lng) {
					return 348
				} else {
					return 350
				}
			}
		} else if lat < 58.599619 {
			if lng < 19.734297 {
				return 364
			} else if lng < 30.456424 {
				if lng < 25.570846 {
					if tzpolygon.Poly[1630].Contains(lat, lng) {
						return 365
					} else {
						return 355
					}
				} else if lng < 28.013635 {
					if lng < 26.792240 {
						if tzpolygon.Poly[1631].Contains(lat, lng) {
							return 355
						} else {
							return 365
						}
					} else if lat < 57.525020 {
						if tzpolygon.Poly[1632].Contains(lat, lng) {
							return 355
						}
						if tzpolygon.Poly[1633].Contains(lat, lng) {
							return 365
						} else {
							return 350
						}
					} else {
						if tzpolygon.Poly[1634].Contains(lat, lng) {
							return 350
						}
						if tzpolygon.Poly[1635].Contains(lat, lng) {
							return 355
						}
						if tzpolygon.Poly[1636].Contains(lat, lng) {
							return 355
						} else {
							return 365
						}
					}
				} else {
					if tzpolygon.Poly[1637].Contains(lat, lng) {
						return 355
					} else {
						return 350
					}
				}
			} else {
				return 350
			}
		} else if lng < 27.890322 {
			if lat < 64.992249 {
				if lng < 21.721693 {
					if tzpolygon.Poly[1638].Contains(lat, lng) {
						return 334
					}
					if tzpolygon.Poly[1639].Contains(lat, lng) {
						return 347
					}
					if tzpolygon.Poly[1640].Contains(lat, lng) {
						return 365
					} else {
						return 364
					}
				} else {
					if tzpolygon.Poly[1641].Contains(lat, lng) {
						return 350
					}
					if tzpolygon.Poly[1642].Contains(lat, lng) {
						return 350
					}
					if tzpolygon.Poly[1643].Contains(lat, lng) {
						return 364
					}
					if tzpolygon.Poly[1644].Contains(lat, lng) {
						return 365
					} else {
						return 334
					}
				}
			} else if lng < 21.721693 {
				if lng < 18.637379 {
					if tzpolygon.Poly[1645].Contains(lat, lng) {
						return 364
					} else {
						return 351
					}
				} else {
					if tzpolygon.Poly[1646].Contains(lat, lng) {
						return 334
					}
					if tzpolygon.Poly[1647].Contains(lat, lng) {
						return 351
					} else {
						return 364
					}
				}
			} else if lat < 68.188564 {
				if tzpolygon.Poly[1648].Contains(lat, lng) {
					return 334
				} else {
					return 364
				}
			} else if lng < 24.806007 {
				if tzpolygon.Poly[1649].Contains(lat, lng) {
					return 351
				}
				if tzpolygon.Poly[1650].Contains(lat, lng) {
					return 364
				} else {
					return 334
				}
			} else {
				if tzpolygon.Poly[1651].Contains(lat, lng) {
					return 334
				} else {
					return 351
				}
			}
		} else if lat < 64.959848 {
			if lng < 34.058951 {
				if lat < 61.779734 {
					if tzpolygon.Poly[1652].Contains(lat, lng) {
						return 334
					}
					if tzpolygon.Poly[1653].Contains(lat, lng) {
						return 365
					} else {
						return 350
					}
				} else {
					if tzpolygon.Poly[1654].Contains(lat, lng) {
						return 350
					} else {
						return 334
					}
				}
			} else {
				return 350
			}
		} else if lng < 34.058951 {
			if lat < 68.139963 {
				if tzpolygon.Poly[1655].Contains(lat, lng) {
					return 350
				} else {
					return 334
				}
			} else if lng < 30.974637 {
				if tzpolygon.Poly[1656].Contains(lat, lng) {
					return 334
				}
				if tzpolygon.Poly[1657].Contains(lat, lng) {
					return 350
				} else {
					return 351
				}
			} else {
				if tzpolygon.Poly[1658].Contains(lat, lng) {
					return 351
				} else {
					return 350
				}
			}
		} else {
			return 350
		}
	} else {
		return 211
	}
}
