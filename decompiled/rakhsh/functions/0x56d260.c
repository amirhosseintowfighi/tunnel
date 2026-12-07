// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.decode
// address: 0x56d260
// body: available
// range: 0x56d260-0x56d3f2 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0056d2ba) */
/* WARNING: Removing unreachable block (ram,0x0056d306) */
/* Golang function info: {@address 00a2a4a0 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:117
   Golang stacktrace signature: func pxcloud-next/internal/entitlement.decode(struct? {8, 8, 8},
   struct? {8, 8}) ??? */

undefined1  [16]
pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_decode
          (uint8 *param_1,int param_2,int param_3,undefined8 param_4,undefined8 param_5)

{
  bool bVar1;
  bytes_Reader *pbVar2;
  encoding_json_Decoder *self;
  errors_errorString *peVar3;
  undefined1 auVar4 [16];
  undefined1 uStack0000000000000000;
  uint8 *puStack0000000000000008;
  int iStack0000000000000010;
  int iStack0000000000000018;
  undefined8 uStack0000000000000020;
  undefined8 uStack0000000000000028;
  
  puStack0000000000000008 = param_1;
  iStack0000000000000018 = param_3;
  iStack0000000000000010 = param_2;
  uStack0000000000000028 = param_5;
  uStack0000000000000020 = param_4;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  pbVar2 = runtime::runtime_newobject(&bytes::bytes_Reader___Struct_type.Type);
  (pbVar2->s).len = iStack0000000000000010;
  (pbVar2->s).cap = iStack0000000000000018;
  (pbVar2->s).array = puStack0000000000000008;
  pbVar2->i = 0;
  pbVar2->prevRune = -1;
  self = runtime::runtime_newobject(&encoding/json::encoding_json_Decoder___Struct_type.Type);
  (self->r).tab = (io_Reader_itab *)&bytes::_bytes_Reader__implements__io_Reader__itab;
  (self->r).data = pbVar2;
  (self->d).useNumber = true;
  auVar4 = encoding/json::encoding_json___Decoder__Decode(self);
  if (auVar4._0_8_ != 0) {
    return auVar4;
  }
  runtime::runtime_newobject(&interface______Interface_type.Type);
  auVar4 = encoding/json::encoding_json___Decoder__Decode(self);
  if (((runtime_itab *)PTR__errors_errorString__implements__error__itab_00b25a10 == auVar4._0_8_) &&
     (bVar1 = runtime::runtime_ifaceeq(auVar4._0_8_,auVar4._8_8_,PTR_gostr_EOF_00b25a18), bVar1)) {
    return ZEXT816(0);
  }
  peVar3 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar3->s).len = 0x15;
  (peVar3->s).str =
       "trailing license datalicense lease expiredinvalid host identitypeer identity missingKCP frame exceeds MTUobserved_peak_packetsconfigure TUN: %s: %wblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expired/proc/self/setgroups"
  ;
  auVar4._8_8_ = peVar3;
  auVar4._0_8_ = &errors::_errors_errorString__implements__error__itab;
  return auVar4;
}

