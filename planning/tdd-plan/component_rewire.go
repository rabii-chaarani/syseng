// Replace the component dependency only for the consumer wires that use
// this endpoint. Preserve their typed port and peer dependencies and the
// position of each edge. Work from copies so an opt-in projection never
// changes the shared architecture input used for other plan modes.
package main

// rewireEndpointWires replaces only the parent's edge and preserves other wire fields.
func rewireEndpointWires(tasks map[string]*taskRecord, parent, child string, wires []string) error {
	for _, name := range wires {
		wire := tasks[name].clone()
		prerequisites, err := wire.strings("prerequisites")
		if err != nil {
			return err
		}
		for index, prerequisite := range prerequisites {
			if prerequisite == parent {
				prerequisites[index] = child
			}
		}
		if err := wire.set("prerequisites", prerequisites); err != nil {
			return err
		}
		tasks[name] = wire
	}
	return nil
}
