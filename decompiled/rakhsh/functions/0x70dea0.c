// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.(*rawConn).SetWriteDeadline
// address: 0x70dea0
// body: available
// range: 0x70dea0-0x70def1 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a62498 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/raw_linux.go:147
   Golang stacktrace signature: func pxcloud-next/internal/carrier.(*rawConn).SetWriteDeadline(8,
   struct? {8, 8, 8}) ???
   Golang signature [from_rtti_method]: func (*rawConn) SetWriteDeadline(time.Time) error
   Golang method in type {@address 007fd8e0 *carrier.rawConn} */

error pxcloud-next/internal/carrier::pxcloud_next_internal_carrier___rawConn__SetWriteDeadline
                (pxcloud_next_internal_carrier_rawConn *self,time_Time param_2)

{
  error eVar1;
  undefined1 uStack0000000000000000;
  pxcloud_next_internal_carrier_rawConn *self_spill;
  time_Time param_2_spill;
  
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  eVar1 = net::net___conn__SetWriteDeadline(&self->socket->conn,param_2);
  return eVar1;
}

