// rea decompile_all
// name: main.(*carrierClassifier).classify
// address: 0x6d0800
// body: available
// range: 0x6d0800-0x6d13d1 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x6d132f to 0x41c940 runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Ghidra Listing reports a terminal call at 0x6d1340 to 0x41c940 runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Ghidra Listing reports a terminal call at 0x6d134f to 0x41c940 runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Ghidra Listing reports a terminal call at 0x6d1360 to 0x41c940 runtime.panicdottypeE (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___carrierClassifier__classify
               (main_carrierClassifier *c,__uint8 packet,int expected,time_Time now,
               __func_int__bool guard,int ~r0,string ~r1,bool ~r2)

{
  byte bVar1;
  undefined4 uVar2;
  code *pcVar3;
  map__11_uint8__container_list_Element m;
  internal_abi_Type *piVar4;
  undefined8 uVar5;
  ushort uVar6;
  ushort uVar7;
  char cVar8;
  char extraout_AL;
  char extraout_AL_00;
  char extraout_AL_01;
  dword extraout_EAX;
  dword extraout_EAX_00;
  undefined8 extraout_RAX;
  int *extraout_RAX_00;
  int extraout_RAX_01;
  undefined8 extraout_RAX_02;
  internal_runtime_maps_Map *piVar9;
  int extraout_RAX_03;
  int extraout_RAX_04;
  int extraout_RAX_05;
  undefined8 extraout_RAX_06;
  undefined8 *extraout_RAX_07;
  undefined8 *extraout_RAX_08;
  int *extraout_RAX_09;
  int *extraout_RAX_10;
  int *extraout_RAX_11;
  int *extraout_RAX_12;
  int *extraout_RAX_13;
  int *piVar10;
  undefined8 *extraout_RAX_14;
  undefined8 *extraout_RAX_15;
  undefined8 *puVar11;
  main_carrierClassifier *extraout_RAX_16;
  undefined8 extraout_RCX;
  uint extraout_RCX_00;
  int iVar12;
  int iVar13;
  int *piVar14;
  void *extraout_RBX;
  void *extraout_RBX_00;
  void *extraout_RBX_01;
  void *extraout_RBX_02;
  void *extraout_RBX_03;
  void *pvVar15;
  undefined8 extraout_RBX_04;
  byte *extraout_RBX_05;
  undefined1 *puVar16;
  undefined1 *unaff_RBP;
  undefined1 *puVar17;
  int in_RSI;
  int extraout_RSI;
  uint64 uVar18;
  int *extraout_RSI_00;
  int extraout_RSI_01;
  int extraout_RSI_02;
  undefined8 *extraout_RSI_03;
  undefined8 *puVar19;
  int extraout_RSI_04;
  undefined7 in_register_00000039;
  int *extraout_RDI;
  int *extraout_RDI_00;
  int *extraout_RDI_01;
  int *extraout_RDI_02;
  void *~r0_00;
  undefined8 extraout_RDI_03;
  void *extraout_RDI_04;
  int extraout_RDI_05;
  undefined8 *extraout_RDI_06;
  void *extraout_RDI_07;
  dword dVar20;
  undefined8 in_R8;
  int *extraout_R8;
  int extraout_R8_00;
  int extraout_R8_01;
  int extraout_R8_02;
  int iVar21;
  int extraout_R8_03;
  undefined8 extraout_R8_04;
  undefined8 uVar22;
  undefined8 extraout_R8_05;
  undefined8 in_R9;
  int extraout_R9;
  int extraout_R9_00;
  int extraout_R9_01;
  int extraout_R9_02;
  int extraout_R9_03;
  undefined8 extraout_R9_04;
  undefined8 extraout_R9_05;
  undefined8 in_R10;
  int extraout_R10;
  int extraout_R10_00;
  int extraout_R10_01;
  int extraout_R10_02;
  undefined8 extraout_R10_03;
  int *extraout_R11;
  int *extraout_R11_00;
  int *extraout_R11_01;
  int *extraout_R11_02;
  int *extraout_R11_03;
  undefined8 *extraout_R11_04;
  int *extraout_R11_05;
  int *extraout_R11_06;
  undefined8 *extraout_R11_07;
  int *extraout_R11_08;
  undefined8 *extraout_R11_09;
  undefined8 *extraout_R11_10;
  int unaff_R14;
  int in_XMM15_Qa;
  int in_XMM15_Qb;
  uint8 id [11];
  
  pvVar15 = (void *)CONCAT71(in_register_00000039,~r2);
  do {
                    /* Unresolved local var: uint8[13] * &key@[???]
                       Unresolved local var: container/list.Element * item@[???]
                       Unresolved local var: int slot@[???]
                       Unresolved local var: int ihl@[???]
                       Unresolved local var: bool ok@[???] */
    puVar16 = (undefined1 *)register0x00000020;
    puVar17 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < (undefined1 *)((int)register0x00000020 + -0x48)) {
      puVar17 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(int *)((int)register0x00000020 + 0x28) = expected;
      *(undefined8 *)((int)register0x00000020 + 0x58) = in_R10;
      if (9 < (uint)~r0) {
        bVar1 = *(byte *)(expected + 9);
        if ((bVar1 == 1) || (bVar1 == 0x11)) {
          iVar12 = 1;
        }
        else {
          iVar12 = 0;
        }
        *(main_carrierClassifier **)((int)register0x00000020 + 0x20) = c;
        *(int *)((int)register0x00000020 + -0x78) = iVar12;
        *(void **)((int)register0x00000020 + 0x38) = pvVar15;
        *(int *)((int)register0x00000020 + 0x30) = ~r0;
        *(int *)((int)register0x00000020 + 0x28) = expected;
        if (bVar1 != 6) {
          if ((in_RSI < 0) || (in_RSI == iVar12)) {
            if (*(int *)((int)register0x00000020 + 0x10) == 0) {
              cVar8 = '\x01';
            }
            else {
              pcVar3 = *(code **)**(undefined8 **)((int)register0x00000020 + 8);
              *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d08b7;
              cVar8 = (*pcVar3)(iVar12);
              c = *(main_carrierClassifier **)((int)register0x00000020 + 0x20);
            }
            if (cVar8 != '\0') {
              *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d08f3;
              main_packetIdentity(*(__uint8 *)((int)register0x00000020 + -200),
                                  *(string *)((int)register0x00000020 + -0xb0));
              *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d090c;
              runtime_concatstring2
                        ((runtime_tmpBuf *)0x0,*(string *)((int)register0x00000020 + -200),
                         *(string *)((int)register0x00000020 + -0xb8),
                         *(string *)((int)register0x00000020 + -0xa8));
              return;
            }
          }
          c->drops = c->drops + 1;
          return;
        }
        *(int *)((int)register0x00000020 + 0x40) = in_RSI;
        uVar6 = *(ushort *)(expected + 6) << 8;
        uVar7 = *(ushort *)(expected + 6) >> 8;
        if ((uVar6 & 0x3fff) == 0 && uVar7 == 0) {
          dVar20 = *(byte *)expected & 0xf;
                    /* Unresolved local var: uint8[13] * &key@[???]
                       Unresolved local var: int header@[???]
                       Unresolved local var: bool ok@[???] */
          if (~r0 < (int)((uint)dVar20 * 4 + 0x14)) {
            c->drops = c->drops + 1;
            return;
          }
          if ((uint)dVar20 * 4 + 0xc < (uint)~r0) {
            if (((uint)(*(byte *)(expected + (uint)dVar20 * 4 + 0xc) >> 4) * 4 < 0x14) ||
               (~r0 < (int)(((uint)dVar20 +
                            (uint)(*(byte *)(expected + (uint)dVar20 * 4 + 0xc) >> 4)) * 4))) {
              c->drops = c->drops + 1;
              return;
            }
            *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d09d8;
            runtime_newobject((internal_abi_Type *)&DAT_00a5d390,(void *)expected);
            *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX;
            *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d09fd;
            main_canonicalTCPKey
                      (*(__uint8 *)((int)register0x00000020 + -200),
                       *(uint8 (*) [13])((int)register0x00000020 + -0xb0),
                       SUB81(*(undefined8 *)((int)register0x00000020 + 0x28),0));
            uVar22 = *(undefined8 *)((int)register0x00000020 + -0xc3);
            *(undefined8 *)((int)register0x00000020 + -0x87) =
                 *(undefined8 *)((int)register0x00000020 + -200);
            *(undefined8 *)((int)register0x00000020 + -0x82) = uVar22;
            puVar11 = *(undefined8 **)((int)register0x00000020 + -0x10);
            *puVar11 = *(undefined8 *)((int)register0x00000020 + -0x87);
            *(undefined8 *)((int)puVar11 + 5) = uVar22;
            if (extraout_AL == '\0') {
              *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) =
                   *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) + 1;
              return;
            }
            *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0a3b;
            hash_crc32_ChecksumIEEE(*(__uint8 *)((int)register0x00000020 + -200),(uint32)puVar11);
            iVar12 = 0;
            if ((extraout_EAX & 1) != 0) {
              iVar12 = 2;
            }
            if ((*(int *)((int)register0x00000020 + 0x40) < 0) ||
               (*(int *)((int)register0x00000020 + 0x40) == iVar12)) {
              *(int *)((int)register0x00000020 + -0x70) = iVar12;
              if (*(int *)((int)register0x00000020 + 0x10) == 0) {
                cVar8 = '\x01';
              }
              else {
                pcVar3 = *(code **)**(undefined8 **)((int)register0x00000020 + 8);
                *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0a8e;
                cVar8 = (*pcVar3)();
              }
              if (cVar8 != '\0') {
                *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0ab9;
                runtime_concatstring2
                          ((runtime_tmpBuf *)0x0,*(string *)((int)register0x00000020 + -200),
                           *(string *)((int)register0x00000020 + -0xb8),
                           *(string *)((int)register0x00000020 + -0xa8));
                return;
              }
            }
            *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) =
                 *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) + 1;
            return;
          }
        }
        else {
          *(undefined8 *)((int)register0x00000020 + -0x92) = 0;
          *(undefined4 *)((int)register0x00000020 + -0x8b) = 0;
          if ((void *)0x13 < pvVar15) {
            if ((byte *)((int)register0x00000020 + -0x92) != (byte *)(expected + 0xc)) {
              *(undefined8 *)((int)register0x00000020 + -0x92) = *(undefined8 *)(expected + 0xc);
            }
            *(ushort *)((int)register0x00000020 + -0x7a) = uVar6 | uVar7;
            *(undefined8 *)((int)register0x00000020 + -0x20) = in_R10;
            *(undefined8 *)((int)register0x00000020 + -0x58) = in_R9;
            *(undefined8 *)((int)register0x00000020 + -0x60) = in_R8;
            *(undefined1 *)((int)register0x00000020 + -0x8a) = 6;
            if ((byte *)((int)register0x00000020 + -0x89) != (byte *)(expected + 4)) {
              *(undefined2 *)((int)register0x00000020 + -0x89) = *(undefined2 *)(expected + 4);
            }
            m = c->entries;
            *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0b9c;
            runtime_mapaccess1((internal_abi_MapType *)&DAT_00a69d78,(internal_runtime_maps_Map *)m,
                               (byte *)((int)register0x00000020 + -0x92),pvVar15);
            iVar12 = *extraout_RAX_00;
            if (iVar12 == 0) {
              iVar13 = *(int *)((int)register0x00000020 + 0x20);
              iVar12 = 0;
              pvVar15 = extraout_RBX;
            }
            else {
              piVar4 = *(internal_abi_Type **)(iVar12 + 0x18);
              if (piVar4 != (internal_abi_Type *)&DAT_00a487f8) {
                    /* WARNING: Subroutine does not return */
                *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1365;
                runtime_panicdottypeE
                          (piVar4,(internal_abi_Type *)&DAT_00a487f8,
                           (internal_abi_Type *)&DAT_00a8ef88);
              }
              *(int *)((int)register0x00000020 + -0x48) = iVar12;
              *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0bec;
              time_Time_Before(*(time_Time *)((int)register0x00000020 + -200),
                               *(time_Time *)((int)register0x00000020 + -0xb0),
                               SUB81(*(undefined8 *)((int)register0x00000020 + -0x60),0));
              if (extraout_AL_00 == '\0') {
                piVar9 = (internal_runtime_maps_Map *)
                         **(undefined8 **)((int)register0x00000020 + 0x20);
                *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0c25;
                runtime_mapdelete((internal_abi_MapType *)&DAT_00a69d78,piVar9,
                                  (undefined1 *)((int)register0x00000020 + -0x92));
                iVar13 = *(int *)((int)register0x00000020 + 0x20);
                piVar10 = *(int **)((int)register0x00000020 + -0x48);
                pvVar15 = extraout_RBX_01;
                if (piVar10[2] == iVar13 + 8) {
                  piVar14 = (int *)piVar10[1];
                  iVar12 = *piVar10;
                  if (runtime_writeBarrier._0_4_ != 0) {
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0c5b;
                    runtime_gcWriteBarrier2();
                    *extraout_R11 = extraout_R9;
                    extraout_R11[1] = extraout_R10;
                    pvVar15 = extraout_RBX_02;
                    piVar10 = extraout_RDI;
                    piVar14 = extraout_R8;
                    iVar12 = extraout_R9;
                  }
                  *piVar14 = iVar12;
                  iVar12 = *piVar10;
                  iVar21 = piVar10[1];
                  if (runtime_writeBarrier._0_4_ != 0) {
                    iVar12 = piVar10[1];
                    iVar21 = piVar10[2];
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0c8f;
                    runtime_gcWriteBarrier5();
                    *extraout_R11_00 = extraout_R9_00;
                    extraout_R11_00[1] = extraout_R10_00;
                    extraout_R11_00[2] = extraout_RAX_01;
                    extraout_R11_00[3] = iVar12;
                    extraout_R11_00[4] = iVar21;
                    pvVar15 = extraout_RBX_03;
                    piVar10 = extraout_RDI_00;
                    iVar12 = extraout_R8_00;
                    iVar21 = extraout_R9_00;
                  }
                  *(int *)(iVar12 + 8) = iVar21;
                  *piVar10 = in_XMM15_Qa;
                  piVar10[1] = in_XMM15_Qb;
                  piVar10[2] = 0;
                  *(int *)(iVar13 + 0x30) = *(int *)(iVar13 + 0x30) + -1;
                }
                iVar12 = 0;
              }
              else {
                iVar13 = *(int *)((int)register0x00000020 + 0x20);
                iVar12 = *(int *)((int)register0x00000020 + -0x48);
                pvVar15 = extraout_RBX_00;
              }
            }
            if ((*(ushort *)((int)register0x00000020 + -0x7a) & 0x1fff) != 0) {
              if (iVar12 == 0) {
                *(int *)(iVar13 + 0x38) = *(int *)(iVar13 + 0x38) + 1;
                return;
              }
              piVar4 = *(internal_abi_Type **)(iVar12 + 0x18);
              if (piVar4 != (internal_abi_Type *)&DAT_00a487f8) {
                    /* WARNING: Subroutine does not return */
                *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1354;
                runtime_panicdottypeE
                          (piVar4,(internal_abi_Type *)&DAT_00a487f8,
                           (internal_abi_Type *)&DAT_00a8ef88);
              }
              iVar12 = *(int *)(iVar12 + 0x20);
              iVar21 = *(int *)(iVar12 + 0x18);
              if ((*(int *)((int)register0x00000020 + 0x40) < 0) ||
                 (*(int *)((int)register0x00000020 + 0x40) == iVar21)) {
                if (*(int *)((int)register0x00000020 + 0x10) == 0) {
                  cVar8 = '\x01';
                }
                else {
                  *(int *)((int)register0x00000020 + -0x28) = iVar12;
                  *(int *)((int)register0x00000020 + -0x70) = iVar21;
                  pcVar3 = *(code **)**(undefined8 **)((int)register0x00000020 + 8);
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0d4c;
                  cVar8 = (*pcVar3)();
                  iVar13 = *(int *)((int)register0x00000020 + 0x20);
                  iVar12 = *(int *)((int)register0x00000020 + -0x28);
                }
                if (cVar8 != '\0') {
                  *(undefined8 *)((int)register0x00000020 + -0x68) = *(undefined8 *)(iVar12 + 0x18);
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0d8c;
                  runtime_concatstring2
                            ((runtime_tmpBuf *)0x0,*(string *)((int)register0x00000020 + -200),
                             *(string *)((int)register0x00000020 + -0xb8),
                             *(string *)((int)register0x00000020 + -0xa8));
                  return;
                }
              }
              *(int *)(iVar13 + 0x38) = *(int *)(iVar13 + 0x38) + 1;
              return;
            }
            *(int *)((int)register0x00000020 + -0x48) = iVar12;
            *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0de5;
            runtime_newobject((internal_abi_Type *)&DAT_00a5d390,pvVar15);
            *(undefined8 *)((int)register0x00000020 + -0x18) = extraout_RAX_02;
            *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0e0a;
            main_canonicalTCPKey
                      (*(__uint8 *)((int)register0x00000020 + -200),
                       *(uint8 (*) [13])((int)register0x00000020 + -0xb0),
                       SUB81(*(undefined8 *)((int)register0x00000020 + 0x28),0));
            uVar22 = *(undefined8 *)((int)register0x00000020 + -0xc3);
            *(undefined8 *)((int)register0x00000020 + -0x87) =
                 *(undefined8 *)((int)register0x00000020 + -200);
            *(undefined8 *)((int)register0x00000020 + -0x82) = uVar22;
            puVar11 = *(undefined8 **)((int)register0x00000020 + -0x18);
            *puVar11 = *(undefined8 *)((int)register0x00000020 + -0x87);
            *(undefined8 *)((int)puVar11 + 5) = uVar22;
            if (extraout_AL_01 == '\0') {
              *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) =
                   *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) + 1;
              return;
            }
            *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0e48;
            hash_crc32_ChecksumIEEE(*(__uint8 *)((int)register0x00000020 + -200),(uint32)puVar11);
            piVar9 = (internal_runtime_maps_Map *)0x0;
            if ((extraout_EAX_00 & 1) != 0) {
              piVar9 = (internal_runtime_maps_Map *)0x2;
            }
            if (((int)*(internal_runtime_maps_Map **)((int)register0x00000020 + 0x40) < 0) ||
               (*(internal_runtime_maps_Map **)((int)register0x00000020 + 0x40) == piVar9)) {
              *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70) = piVar9;
              if (*(int *)((int)register0x00000020 + 0x10) == 0) {
                cVar8 = '\x01';
              }
              else {
                pcVar3 = *(code **)**(undefined8 **)((int)register0x00000020 + 8);
                *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0e9c;
                cVar8 = (*pcVar3)();
                piVar9 = *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70);
              }
              if (cVar8 != '\0') {
                iVar12 = *(int *)((int)register0x00000020 + -0x48);
                if (iVar12 == 0) {
                  piVar10 = *(int **)((int)register0x00000020 + 0x20);
                  if (*piVar10 == 0) {
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0f65;
                    runtime_makemap_small(piVar9);
                    if (runtime_writeBarrier._0_4_ == 0) {
                      piVar10 = *(int **)((int)register0x00000020 + 0x20);
                      iVar12 = extraout_RAX_03;
                    }
                    else {
                      piVar10 = *(int **)((int)register0x00000020 + 0x20);
                      *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0f88;
                      runtime_gcWriteBarrier2();
                      *extraout_R11_01 = extraout_RAX_04;
                      extraout_R11_01[1] = extraout_RSI;
                      iVar12 = extraout_RAX_04;
                    }
                    *piVar10 = iVar12;
                  }
                  piVar9 = (internal_runtime_maps_Map *)*piVar10;
                  if (piVar9 == (internal_runtime_maps_Map *)0x0) {
                    uVar18 = 0;
                  }
                  else {
                    uVar18 = piVar9->used;
                  }
                  if (0x3ff < (int)uVar18) {
                    if (piVar10[6] == 0) {
                      iVar12 = 0;
                    /* Unresolved local var: container/list.Element * old@[???] */
                    }
                    else {
                      iVar12 = piVar10[1];
                    }
                    piVar4 = *(internal_abi_Type **)(iVar12 + 0x18);
                    if (piVar4 != (internal_abi_Type *)&DAT_00a487f8) {
                    /* WARNING: Subroutine does not return */
                      *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1334;
                      runtime_panicdottypeE
                                (piVar4,(internal_abi_Type *)&DAT_00a487f8,
                                 (internal_abi_Type *)&DAT_00a8ef88);
                    }
                    *(int *)((int)register0x00000020 + -0x40) = iVar12;
                    pvVar15 = *(void **)(iVar12 + 0x20);
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0ff0;
                    runtime_mapdelete((internal_abi_MapType *)&DAT_00a69d78,piVar9,pvVar15);
                    iVar12 = *(int *)((int)register0x00000020 + 0x20);
                    piVar10 = *(int **)((int)register0x00000020 + -0x40);
                    if (piVar10[2] == iVar12 + 8) {
                      piVar14 = (int *)piVar10[1];
                      iVar13 = *piVar10;
                      if (runtime_writeBarrier._0_4_ != 0) {
                        *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1025;
                        runtime_gcWriteBarrier2();
                        *extraout_R11_02 = extraout_R8_01;
                        extraout_R11_02[1] = extraout_R9_01;
                        piVar14 = extraout_RSI_00;
                        piVar10 = extraout_RDI_01;
                        iVar13 = extraout_R8_01;
                      }
                      *piVar14 = iVar13;
                      iVar13 = *piVar10;
                      iVar21 = piVar10[1];
                      if (runtime_writeBarrier._0_4_ != 0) {
                        iVar13 = piVar10[2];
                        *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1059;
                        runtime_gcWriteBarrier5();
                        *extraout_R11_03 = extraout_R8_02;
                        extraout_R11_03[1] = extraout_R9_02;
                        extraout_R11_03[2] = extraout_R10_01;
                        extraout_R11_03[3] = extraout_RAX_05;
                        extraout_R11_03[4] = iVar13;
                        iVar13 = extraout_RSI_01;
                        piVar10 = extraout_RDI_02;
                        iVar21 = extraout_R8_02;
                      }
                      *(int *)(iVar13 + 8) = iVar21;
                      *piVar10 = in_XMM15_Qa;
                      piVar10[1] = in_XMM15_Qb;
                      piVar10[2] = 0;
                      piVar10 = (int *)(iVar12 + 0x30);
                      *piVar10 = *piVar10 + -1;
                    }
                  }
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d10a5;
                  time_Time_Add(*(time_Time *)((int)register0x00000020 + -200),
                                *(time_Duration *)((int)register0x00000020 + -0x60),
                                *(time_Time *)((int)register0x00000020 + -0xb0));
                  *(undefined8 *)((int)register0x00000020 + -0x60) = extraout_RAX_06;
                  *(undefined8 *)((int)register0x00000020 + -0x58) = extraout_RBX_04;
                  *(undefined8 *)((int)register0x00000020 + -0x20) = extraout_RCX;
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d10cd;
                  runtime_mallocgcSmallScanNoHeaderSC6
                            (0x38,(internal_abi_Type *)&DAT_00ab20e8,true,~r0_00);
                  uVar2 = *(undefined4 *)((int)register0x00000020 + -0x8b);
                  *extraout_RAX_07 = *(undefined8 *)((int)register0x00000020 + -0x92);
                  *(undefined4 *)((int)extraout_RAX_07 + 7) = uVar2;
                  uVar22 = *(undefined8 *)
                            ((int)*(undefined8 **)((int)register0x00000020 + -0x18) + 5);
                  *(undefined8 *)((int)extraout_RAX_07 + 0xb) =
                       **(undefined8 **)((int)register0x00000020 + -0x18);
                  extraout_RAX_07[2] = uVar22;
                  extraout_RAX_07[3] = *(undefined8 *)((int)register0x00000020 + -0x70);
                  extraout_RAX_07[4] = *(undefined8 *)((int)register0x00000020 + -0x60);
                  extraout_RAX_07[5] = *(undefined8 *)((int)register0x00000020 + -0x58);
                  if (runtime_writeBarrier._0_4_ == 0) {
                    uVar22 = *(undefined8 *)((int)register0x00000020 + -0x20);
                    puVar11 = extraout_RAX_07;
                  }
                  else {
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d112b;
                    runtime_gcWriteBarrier2();
                    uVar22 = *(undefined8 *)((int)register0x00000020 + -0x20);
                    *extraout_R11_04 = uVar22;
                    extraout_R11_04[1] = extraout_RDI_03;
                    puVar11 = extraout_RAX_08;
                  }
                  *(undefined8 **)((int)register0x00000020 + -0x30) = puVar11;
                  puVar11[6] = uVar22;
                  pvVar15 = *(void **)((int)register0x00000020 + 0x20);
                  if (*(int *)((int)pvVar15 + 8) == 0) {
                    iVar12 = (int)pvVar15 + 8;
                    if (runtime_writeBarrier._0_4_ != 0) {
                      *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1171;
                      runtime_gcWriteBarrier3();
                      *extraout_R11_05 = extraout_R8_03;
                      extraout_R11_05[1] = extraout_R9_03;
                      extraout_R11_05[2] = extraout_R10_02;
                      pvVar15 = extraout_RDI_04;
                      iVar12 = extraout_R8_03;
                    }
                    *(int *)((int)pvVar15 + 8) = iVar12;
                    *(int *)((int)pvVar15 + 0x10) = iVar12;
                    *(undefined8 *)((int)pvVar15 + 0x30) = 0;
                  }
                  *(undefined8 *)((int)register0x00000020 + -0x38) =
                       *(undefined8 *)((int)pvVar15 + 0x10);
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d11ae;
                  runtime_mallocgcSmallScanNoHeaderSC5
                            (0x28,(internal_abi_Type *)&DAT_00ab21a8,true,pvVar15);
                  extraout_RAX_09[3] = (int)&DAT_00a487f8;
                  if (runtime_writeBarrier._0_4_ == 0) {
                    iVar12 = *(int *)((int)register0x00000020 + -0x30);
                    piVar10 = extraout_RAX_09;
                  }
                  else {
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d11d1;
                    runtime_gcWriteBarrier1();
                    iVar12 = *(int *)((int)register0x00000020 + -0x30);
                    *extraout_R11_06 = iVar12;
                    piVar10 = extraout_RAX_10;
                  }
                  piVar10[4] = iVar12;
                  if (runtime_writeBarrier._0_4_ == 0) {
                    piVar14 = *(int **)((int)register0x00000020 + -0x38);
                  }
                  else {
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d11f8;
                    runtime_gcWriteBarrier1();
                    piVar14 = *(int **)((int)register0x00000020 + -0x38);
                    *extraout_R11_07 = piVar14;
                    piVar10 = extraout_RAX_11;
                  }
                  piVar10[1] = (int)piVar14;
                  iVar12 = *piVar14;
                  if (runtime_writeBarrier._0_4_ != 0) {
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d121b;
                    runtime_gcWriteBarrier3();
                    *extraout_R11_08 = extraout_RSI_02;
                    extraout_R11_08[1] = (int)extraout_RAX_12;
                    extraout_R11_08[2] = extraout_RDI_05;
                    piVar10 = extraout_RAX_12;
                    iVar12 = extraout_RSI_02;
                  }
                  *piVar10 = iVar12;
                  *piVar14 = (int)piVar10;
                  iVar12 = *piVar10;
                  puVar19 = *(undefined8 **)((int)register0x00000020 + 0x20);
                  puVar11 = puVar19 + 1;
                  if (runtime_writeBarrier._0_4_ != 0) {
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1253;
                    runtime_gcWriteBarrier4();
                    *extraout_R11_09 = extraout_RAX_13;
                    extraout_R11_09[1] = extraout_R8_04;
                    extraout_R11_09[2] = extraout_RDI_06;
                    extraout_R11_09[3] = extraout_R9_04;
                    piVar10 = extraout_RAX_13;
                    puVar19 = extraout_RSI_03;
                    puVar11 = extraout_RDI_06;
                  }
                  *(int **)((int)register0x00000020 + -0x50) = piVar10;
                  *(int **)(iVar12 + 8) = piVar10;
                  piVar10[2] = (int)puVar11;
                  puVar19[6] = puVar19[6] + 1;
                  piVar9 = (internal_runtime_maps_Map *)*puVar19;
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1287;
                  runtime_mapassign((internal_abi_MapType *)&DAT_00a69d78,piVar9,
                                    (undefined1 *)((int)register0x00000020 + -0x92),puVar11);
                  if (runtime_writeBarrier._0_4_ == 0) {
                    uVar22 = *(undefined8 *)((int)register0x00000020 + -0x50);
                    puVar11 = extraout_RAX_14;
                  }
                  else {
                    uVar5 = *extraout_RAX_14;
                    *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d129f;
                    runtime_gcWriteBarrier2();
                    uVar22 = *(undefined8 *)((int)register0x00000020 + -0x50);
                    *extraout_R11_10 = uVar22;
                    extraout_R11_10[1] = uVar5;
                    puVar11 = extraout_RAX_15;
                  }
                  *puVar11 = uVar22;
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d12ce;
                  runtime_concatstring2
                            ((runtime_tmpBuf *)0x0,*(string *)((int)register0x00000020 + -200),
                             *(string *)((int)register0x00000020 + -0xb8),
                             *(string *)((int)register0x00000020 + -0xa8));
                  return;
                }
                piVar4 = *(internal_abi_Type **)(iVar12 + 0x18);
                if (piVar4 != (internal_abi_Type *)&DAT_00a487f8) {
                    /* WARNING: Subroutine does not return */
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1345;
                  runtime_panicdottypeE
                            (piVar4,(internal_abi_Type *)&DAT_00a487f8,
                             (internal_abi_Type *)&DAT_00a8ef88);
                }
                iVar12 = *(int *)(iVar12 + 0x20);
                piVar10 = *(int **)((int)register0x00000020 + -0x18);
                if (((*piVar10 == *(int *)(iVar12 + 0xb)) &&
                    (*(sdword *)(iVar12 + 0x13) == (sdword)piVar10[1])) &&
                   (*(char *)((int)piVar10 + 0xc) == *(char *)(iVar12 + 0x17))) {
                  *(undefined8 *)((int)register0x00000020 + -0x68) = *(undefined8 *)(iVar12 + 0x18);
                  *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d0f38;
                  runtime_concatstring2
                            ((runtime_tmpBuf *)0x0,*(string *)((int)register0x00000020 + -200),
                             *(string *)((int)register0x00000020 + -0xb8),
                             *(string *)((int)register0x00000020 + -0xa8));
                  return;
                }
                *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) =
                     *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) + 1;
                return;
              }
            }
            *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) =
                 *(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x38) + 1;
            return;
          }
          *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d136a;
          runtime_panicBounds();
        }
        *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d136f;
        runtime_panicBounds();
      }
      puVar16 = (undefined1 *)((int)register0x00000020 + -200);
      *(undefined8 *)((int)register0x00000020 + -0xd0) = 0x6d1374;
      runtime_panicBounds();
      c = extraout_RAX_16;
      ~r0 = extraout_RCX_00;
      expected = (int)extraout_RBX_05;
      in_RSI = extraout_RSI_04;
      pvVar15 = extraout_RDI_07;
      in_R8 = extraout_R8_05;
      in_R9 = extraout_R9_05;
      in_R10 = extraout_R10_03;
    }
    *(main_carrierClassifier **)(puVar16 + 0x20) = c;
    *(int *)(puVar16 + 0x28) = expected;
    *(int *)(puVar16 + 0x30) = ~r0;
    *(void **)(puVar16 + 0x38) = pvVar15;
    *(int *)(puVar16 + 0x40) = in_RSI;
    *(undefined8 *)(puVar16 + 0x48) = in_R8;
    *(undefined8 *)(puVar16 + 0x50) = in_R9;
    *(undefined8 *)(puVar16 + 0x58) = in_R10;
    *(undefined8 *)(puVar16 + -8) = 0x6d13a5;
    runtime_morestack_noctxt();
    c = *(main_carrierClassifier **)(puVar16 + 0x20);
    expected = *(int *)(puVar16 + 0x28);
    ~r0 = *(int *)(puVar16 + 0x30);
    pvVar15 = *(void **)(puVar16 + 0x38);
    in_RSI = *(int *)(puVar16 + 0x40);
    in_R8 = *(undefined8 *)(puVar16 + 0x48);
    in_R9 = *(undefined8 *)(puVar16 + 0x50);
    in_R10 = *(undefined8 *)(puVar16 + 0x58);
    register0x00000020 = (BADSPACEBASE *)puVar16;
    unaff_RBP = puVar17;
  } while( true );
}

